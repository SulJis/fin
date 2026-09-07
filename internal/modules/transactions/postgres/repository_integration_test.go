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
	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
	accountspostgres "github.com/suljis/fin/internal/modules/accounts/postgres"
	"github.com/suljis/fin/internal/modules/categories"
	categoriespostgres "github.com/suljis/fin/internal/modules/categories/postgres"
	"github.com/suljis/fin/internal/modules/transactions"
	transactionspostgres "github.com/suljis/fin/internal/modules/transactions/postgres"
	"github.com/suljis/fin/internal/pagination"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

func TestAtomicTransferReconcilesBalancesAndRateHistory(t *testing.T) {
	ctx, pool := transferTestPool(t)
	userID, sourceID, destinationID, alternateSourceID, alternateDestinationID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	categoryID := uuid.New()
	opening := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	occurredAt := time.Date(2026, time.August, 12, 9, 30, 0, 0, time.UTC)

	if _, err := pool.Exec(ctx,
		`INSERT INTO identity.users (id, email, password_hash) VALUES ($1, $2, 'test')`,
		userID, userID.String()+"@example.com",
	); err != nil {
		t.Fatal(err)
	}
	for _, account := range []struct {
		id, currencyID uuid.UUID
		name           string
		openingCents   int64
	}{
		{id: sourceID, currencyID: uuid.MustParse("00000000-0000-0000-0000-000000000003"), name: "Cash", openingCents: 20000},
		{id: destinationID, currencyID: uuid.MustParse("00000000-0000-0000-0000-000000000001"), name: "Reserve"},
		{id: alternateSourceID, currencyID: uuid.MustParse("00000000-0000-0000-0000-000000000003"), name: "Other USD"},
		{id: alternateDestinationID, currencyID: uuid.MustParse("00000000-0000-0000-0000-000000000001"), name: "Other EUR"},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO accounts (
				id, user_id, name, currency_id, account_type, opening_balance_cents,
				opening_balance_at, include_in_position, version
			) VALUES ($1, $2, $3, $4, 'checking', $5, $6, true, 1)`,
			account.id, userID, account.name, account.currencyID, account.openingCents, opening,
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO categories (id, user_id, name, type) VALUES ($1, $2, 'Bank fees', 'expense')`,
		categoryID, userID,
	); err != nil {
		t.Fatal(err)
	}

	accountRepository := accountspostgres.NewRepository(pool)
	categoryRepository := categoriespostgres.NewRepository(pool)
	transferRepository := transactionspostgres.NewRepository(pool)
	manager := transactionpostgres.NewManager(pool)
	commands := transactions.NewCommands(
		transferRepository,
		accounts.NewQueries(accountRepository),
		categories.NewQueries(categoryRepository),
		manager,
		id.GeneratorFunc(id.New),
		clock.SourceFunc(func() time.Time { return occurredAt.Add(time.Minute) }),
	)
	queries := transactions.NewQueries(transferRepository)

	transferID, err := commands.CreateTransfer(ctx, userID, transactions.TransferInput{
		SourceAccountID: sourceID, DestinationAccountID: destinationID,
		SourceAmount: "100.00", DestinationAmount: "92.35", ExchangeRate: "0.9235",
		CommissionSide: "destination", CommissionAmount: "1.25",
		CommissionCategoryID: categoryID, OccurredAt: occurredAt, Description: "Reserve",
	})
	if err != nil {
		t.Fatal(err)
	}
	view, err := queries.GetTransfer(ctx, userID, transferID)
	if err != nil || view.Source.AmountCents != 10000 || view.Destination.AmountCents != 9235 ||
		view.Commission == nil || view.Commission.AmountCents != 125 || view.ExchangeRate != "0.9235" {
		t.Fatalf("unexpected transfer view: %+v, %v", view, err)
	}
	source, err := accountRepository.GetView(ctx, userID, sourceID)
	if err != nil || source.CurrentBalanceCents != 10000 {
		t.Fatalf("source balance = %+v, %v", source, err)
	}
	destination, err := accountRepository.GetView(ctx, userID, destinationID)
	if err != nil || destination.CurrentBalanceCents != 9110 {
		t.Fatalf("destination balance = %+v, %v", destination, err)
	}
	ledger, err := queries.ListLedger(
		ctx, userID, transactions.Filter{}, pagination.New(1, 10),
	)
	if err != nil || ledger.Total != 1 || len(ledger.Items) != 1 ||
		ledger.Items[0].Kind != transactions.ActivityTransfer {
		t.Fatalf("unexpected logical ledger: %+v, %v", ledger, err)
	}
	activity, err := queries.ListAccountActivity(
		ctx, userID, destinationID, pagination.New(1, 10),
	)
	if err != nil || activity.Total != 1 || len(activity.Items) != 1 ||
		activity.Items[0].TransferID != transferID || activity.Items[0].AmountCents != 9110 ||
		activity.Items[0].BalanceAfterCents != 9110 ||
		activity.Items[0].CategoryName != "Transfer in · fee included" {
		t.Fatalf("unexpected destination activity: %+v, %v", activity, err)
	}
	suggestion, err := queries.LatestRate(
		ctx, userID, alternateSourceID, alternateDestinationID, occurredAt.Add(time.Hour),
	)
	if err != nil || suggestion.Rate != "0.9235" || !suggestion.OccurredAt.Equal(occurredAt) {
		t.Fatalf("unexpected currency-pair suggestion: %+v, %v", suggestion, err)
	}

	if err = commands.DeleteTransfer(ctx, userID, transferID); err != nil {
		t.Fatal(err)
	}
	source, _ = accountRepository.GetView(ctx, userID, sourceID)
	destination, _ = accountRepository.GetView(ctx, userID, destinationID)
	if source.CurrentBalanceCents != 20000 || destination.CurrentBalanceCents != 0 {
		t.Fatalf("delete did not restore balances: source=%d destination=%d",
			source.CurrentBalanceCents, destination.CurrentBalanceCents)
	}
}

func TestTransferRepositoryRollsBackPartialMovements(t *testing.T) {
	ctx, pool := transferTestPool(t)
	userID, sourceID, missingAccountID := uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, time.August, 12, 9, 30, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx,
		`INSERT INTO identity.users (id, email, password_hash) VALUES ($1, $2, 'test')`,
		userID, userID.String()+"@example.com",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO accounts (
			id, user_id, name, currency_id, account_type, opening_balance_cents,
			opening_balance_at, include_in_position, version
		) VALUES ($1, $2, 'Cash', '00000000-0000-0000-0000-000000000003', 'checking', 0, $3, true, 1)`,
		sourceID, userID, now.Add(-time.Hour),
	); err != nil {
		t.Fatal(err)
	}
	repository := transactionspostgres.NewRepository(pool)
	manager := transactionpostgres.NewManager(pool)
	transferID := uuid.New()
	transfer := transactions.Transfer{
		ID: transferID, UserID: userID, ExchangeRate: "1", OccurredAt: now,
		CreatedAt: now, UpdatedAt: now,
	}
	transfer.Source = transactions.Transaction{
		ID: uuid.New(), UserID: userID, AccountID: sourceID, Type: transactions.Expense,
		AmountCents: 100, OccurredAt: now, CreatedAt: now, UpdatedAt: now,
		TransferID: transferID, TransferRole: transactions.TransferSource,
	}
	transfer.Destination = transactions.Transaction{
		ID: uuid.New(), UserID: userID, AccountID: missingAccountID, Type: transactions.Income,
		AmountCents: 100, OccurredAt: now, CreatedAt: now, UpdatedAt: now,
		TransferID: transferID, TransferRole: transactions.TransferDestination,
	}
	err := manager.WithinTransaction(ctx, func(txCtx context.Context) error {
		return repository.CreateTransfer(txCtx, transfer)
	})
	if err == nil {
		t.Fatal("expected destination foreign-key failure")
	}
	var transferCount, movementCount int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM transfers WHERE id = $1`, transferID).Scan(&transferCount); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM transactions WHERE transfer_id = $1`, transferID).Scan(&movementCount); err != nil {
		t.Fatal(err)
	}
	if transferCount != 0 || movementCount != 0 {
		t.Fatalf("partial transfer committed: transfers=%d movements=%d", transferCount, movementCount)
	}
}

func transferTestPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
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
	source, err := iofs.New(migrations.Files, ".")
	if err != nil {
		t.Fatal(err)
	}
	migrator, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err = migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool
}
