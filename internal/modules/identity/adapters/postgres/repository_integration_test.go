//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/suljis/fin/db/migrations"
	"github.com/suljis/fin/internal/modules/identity"
	identitypostgres "github.com/suljis/fin/internal/modules/identity/adapters/postgres"
	identitysecurity "github.com/suljis/fin/internal/modules/identity/adapters/security"
	identitycommands "github.com/suljis/fin/internal/modules/identity/commands"
	identityqueries "github.com/suljis/fin/internal/modules/identity/queries"
	"github.com/suljis/fin/internal/modules/profile"
	profilepostgres "github.com/suljis/fin/internal/modules/profile/adapters/postgres"
	profilecommands "github.com/suljis/fin/internal/modules/profile/commands"
	profilequeries "github.com/suljis/fin/internal/modules/profile/queries"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

func TestIdentitySessionAndProfileLifecycle(t *testing.T) {
	ctx := context.Background()
	container, err := postgrescontainer.Run(
		ctx,
		"postgres:18",
		postgrescontainer.WithDatabase("fin"),
		postgrescontainer.WithUsername("postgres"),
		postgrescontainer.WithPassword("postgres"),
		postgrescontainer.BasicWaitStrategies(),
	)
	if err != nil {
		t.Skipf("Docker unavailable: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	applyMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	identityRepository := identitypostgres.NewRepository(pool)
	txManager := transactionpostgres.NewManager(pool)
	rollbackErr := errors.New("roll back")
	err = txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if addErr := identityRepository.AddUser(txCtx, identity.User{
			ID: uuid.New(), Email: "rollback@example.com", PasswordHash: "unused",
		}); addErr != nil {
			return addErr
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("unexpected rollback error: %v", err)
	}
	rolledBackUser, err := identityRepository.GetUserByEmail(ctx, "rollback@example.com")
	if err != nil || rolledBackUser != nil {
		t.Fatalf("transaction was not rolled back: user=%+v err=%v", rolledBackUser, err)
	}
	identityCommands := identitycommands.NewService(
		identityRepository,
		txManager,
		identitysecurity.BcryptHasher{},
		identitysecurity.RandomTokenGenerator{},
		24*time.Hour,
		id.GeneratorFunc(id.New),
		clock.SourceFunc(clock.Now),
	)
	identityQueries := identityqueries.NewService(identityRepository, clock.SourceFunc(clock.Now))
	token, err := identityCommands.Register(
		ctx, "user@example.com", "correct-horse-battery-staple", "integration-test", "127.0.0.1",
	)
	if err != nil {
		t.Fatal(err)
	}
	principal, err := identityQueries.Authenticate(ctx, token)
	if err != nil || principal.Email != "user@example.com" {
		t.Fatalf("unexpected principal: %+v, %v", principal, err)
	}

	profileRepository := profilepostgres.NewRepository(pool)
	profileCommands := profilecommands.NewService(profileRepository)
	profileQueries := profilequeries.NewService(profileRepository)
	current, err := profileQueries.Get(ctx, principal.UserID)
	if err != nil || current.Email != principal.Email || current.DisplayName != "" {
		t.Fatalf("unexpected empty profile: %+v, %v", current, err)
	}
	current, err = profileCommands.Update(ctx, principal.UserID, profile.Update{DisplayName: "Ada"})
	if err != nil || current.DisplayName != "Ada" || current.CreatedAt == nil {
		t.Fatalf("unexpected saved profile: %+v, %v", current, err)
	}

	if err = identityCommands.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	_, err = identityQueries.Authenticate(ctx, token)
	if !errors.Is(err, identity.ErrUnauthenticated) {
		t.Fatalf("expected revoked session to be rejected, got %v", err)
	}
}

func applyMigrations(t *testing.T, dsn string) {
	t.Helper()
	source, err := iofs.New(migrations.Files, ".")
	if err != nil {
		t.Fatal(err)
	}
	migrator, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = migrator.Close() })
	if err = migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatal(err)
	}
}
