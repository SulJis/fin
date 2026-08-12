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
	accountspostgres "github.com/suljis/fin/internal/modules/accounts/postgres"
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
	if _, err = pool.Exec(
		ctx,
		`INSERT INTO identity.users (id, email, password_hash) VALUES ($1, $2, 'test')`,
		userID,
		userID.String()+"@example.com",
	); err != nil {
		t.Fatal(err)
	}
	account, err := accounts.NewOwned(
		uuid.New(),
		userID,
		accounts.CreateInput{
			Name:                "Cash",
			CurrencyCode:        "usd",
			Type:                "cash",
			OpeningBalanceCents: 12500,
			OpeningBalanceAt:    now,
			IncludeInPosition:   true,
		},
		now,
	)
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
	if err != nil || view.Currency.Code != "USD" || view.Currency.Name != "US Dollar" ||
		view.CurrentBalanceCents != 12500 {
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

func TestPositionReportUsesNativeCurrencyAndAsOfBoundaries(t *testing.T) {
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

	userID, otherUserID := uuid.New(), uuid.New()
	accountID, usdAccountID, excludedAccountID, archivedAccountID, otherAccountID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	categoryID, expenseCategoryID, otherCategoryID := uuid.New(), uuid.New(), uuid.New()
	from := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	asOf := time.Date(2026, time.July, 11, 10, 0, 0, 0, time.UTC)

	for _, user := range []uuid.UUID{userID, otherUserID} {
		if _, err = pool.Exec(
			ctx,
			`INSERT INTO identity.users (id, email, password_hash) VALUES ($1, $2, 'test')`,
			user,
			user.String()+"@example.com",
		); err != nil {
			t.Fatal(err)
		}
	}
	for _, category := range []struct {
		id, userID uuid.UUID
		name, kind string
	}{
		{id: categoryID, userID: userID, name: "Income", kind: "income"},
		{id: expenseCategoryID, userID: userID, name: "Expense", kind: "expense"},
		{id: otherCategoryID, userID: otherUserID, name: "Income", kind: "income"},
	} {
		if _, err = pool.Exec(
			ctx,
			`INSERT INTO categories (id, user_id, name, type) VALUES ($1, $2, $3, $4)`,
			category.id,
			category.userID,
			category.name,
			category.kind,
		); err != nil {
			t.Fatal(err)
		}
	}
	insertAccount := func(id, owner uuid.UUID, currencyID string, balance int64, included bool, archivedAt *time.Time) {
		t.Helper()
		_, insertErr := pool.Exec(ctx, `
			INSERT INTO accounts (
				id, user_id, name, currency_id, account_type, opening_balance_cents,
				opening_balance_at, include_in_position, archived_at
			) VALUES ($1, $2, $3, $4, 'checking', $5, $6, $7, $8)`,
			id, owner, "Account "+id.String(), currencyID, balance, from, included, archivedAt,
		)
		if insertErr != nil {
			t.Fatal(insertErr)
		}
	}
	archivedAt := asOf.Add(-time.Hour)
	insertAccount(accountID, userID, "00000000-0000-0000-0000-000000000001", 10000, true, nil)
	insertAccount(usdAccountID, userID, "00000000-0000-0000-0000-000000000003", 500000, true, nil)
	insertAccount(
		excludedAccountID,
		userID,
		"00000000-0000-0000-0000-000000000001",
		700000,
		false,
		nil,
	)
	insertAccount(
		archivedAccountID,
		userID,
		"00000000-0000-0000-0000-000000000001",
		800000,
		true,
		&archivedAt,
	)
	insertAccount(
		otherAccountID,
		otherUserID,
		"00000000-0000-0000-0000-000000000001",
		900000,
		true,
		nil,
	)

	insertTransaction := func(id, owner, account, category uuid.UUID, kind string, cents int64, occurred time.Time, deleted bool) {
		t.Helper()
		var deletedAt any
		if deleted {
			deletedAt = occurred.Add(time.Hour)
		}
		_, insertErr := pool.Exec(ctx, `
			INSERT INTO transactions (
				id, user_id, account_id, category_id, type, amount_cents, occurred_at, deleted_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			id, owner, account, category, kind, cents, occurred, deletedAt,
		)
		if insertErr != nil {
			t.Fatal(insertErr)
		}
	}
	insertTransaction(
		uuid.New(),
		userID,
		accountID,
		categoryID,
		"income",
		2000,
		time.Date(2026, time.June, 10, 9, 0, 0, 0, time.UTC),
		false,
	)
	insertTransaction(
		uuid.New(),
		userID,
		accountID,
		expenseCategoryID,
		"expense",
		500,
		time.Date(2026, time.July, 1, 9, 0, 0, 0, time.UTC),
		false,
	)
	insertTransaction(
		uuid.New(),
		userID,
		accountID,
		categoryID,
		"income",
		99999,
		asOf.Add(time.Hour),
		false,
	)
	insertTransaction(
		uuid.New(),
		userID,
		accountID,
		categoryID,
		"income",
		88888,
		asOf.Add(-time.Hour),
		true,
	)
	insertTransaction(
		uuid.New(),
		otherUserID,
		otherAccountID,
		otherCategoryID,
		"income",
		77777,
		asOf.Add(-time.Hour),
		false,
	)

	report, err := accountspostgres.NewRepository(pool).
		PositionReport(ctx, userID, "EUR", from, asOf, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Accounts) != 1 || report.Accounts[0].UUID != accountID ||
		report.Accounts[0].BalanceCents != 11500 {
		t.Fatalf("unexpected account positions: %+v", report.Accounts)
	}
	if len(report.History) < 2 || report.History[0].At != from ||
		report.History[0].BalanceCents != 10000 {
		t.Fatalf("unexpected history start: %+v", report.History)
	}
	last := report.History[len(report.History)-1]
	if last.At != asOf || last.BalanceCents != 11500 {
		t.Fatalf("unexpected as-of position: %+v", last)
	}
	foundAfterFirstIncome := false
	for _, point := range report.History {
		if point.At.Equal(time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC)) &&
			point.BalanceCents == 12000 {
			foundAfterFirstIncome = true
		}
	}
	if !foundAfterFirstIncome {
		t.Fatalf("history did not incorporate signed activity: %+v", report.History)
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
