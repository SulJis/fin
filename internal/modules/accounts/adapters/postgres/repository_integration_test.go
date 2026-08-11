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
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/suljis/fin/db/migrations"
	"github.com/suljis/fin/internal/modules/accounts"
	accountspostgres "github.com/suljis/fin/internal/modules/accounts/adapters/postgres"
	"github.com/suljis/fin/internal/pagination"
)

func TestRepositoryCollectionLifecycleAndOptimisticLocking(t *testing.T) {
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
	repository := accountspostgres.NewRepository(pool)
	now := time.Date(2026, time.July, 11, 10, 0, 0, 0, time.UTC)
	userID := uuid.New()
	if _, err = pool.Exec(ctx, `INSERT INTO identity.users (id, email, password_hash) VALUES ($1, $2, 'test')`, userID, userID.String()+"@example.com"); err != nil {
		t.Fatal(err)
	}
	account, err := accounts.NewOwned(uuid.New(), userID, accounts.Input{Name: "Cash", CurrencyCode: "usd", Type: "cash", OpeningBalanceCents: 12500, OpeningBalanceAt: now, IncludeInPosition: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := repository.Add(ctx, account)
	if err != nil {
		t.Fatal(err)
	}
	if stored.CurrencyCode() != "USD" || stored.Version() != 1 {
		t.Fatalf("unexpected stored account")
	}
	view, err := repository.GetView(ctx, userID, stored.ID())
	if err != nil || view.Currency.Code != "USD" || view.Currency.Name != "US Dollar" || view.CurrentBalanceCents != 12500 {
		t.Fatalf("unexpected account view: %+v, %v", view, err)
	}
	list, err := repository.List(ctx, userID, accounts.Filter{}, pagination.New(1, 10))
	if err != nil || list.Total != 1 || len(list.Items) != 1 {
		t.Fatalf("unexpected account list: %+v, %v", list, err)
	}
	stale := stored
	if err = stored.Rename("Reserve", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	stored, err = repository.Save(ctx, stored)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Version() != 2 || stored.Name() != "Reserve" {
		t.Fatalf("save not applied")
	}
	if err = stale.Rename("Stale", now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, err = repository.Save(ctx, stale)
	if !errors.Is(err, accounts.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	if err = repository.Remove(ctx, stored); err != nil {
		t.Fatal(err)
	}
	_, err = repository.Get(ctx, userID, stored.ID())
	if !errors.Is(err, accounts.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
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
