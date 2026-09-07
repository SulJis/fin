package transactions_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/modules/transactions"
)

type repositoryFake struct {
	current         transactions.Transaction
	created         transactions.Transaction
	updated         transactions.Transaction
	getCalled       bool
	transfer        transactions.Transfer
	currentTransfer transactions.Transfer
	transferErr     error
}

func (r *repositoryFake) CreateTransfer(_ context.Context, transfer transactions.Transfer) error {
	r.transfer = transfer
	return r.transferErr
}

func (r *repositoryFake) GetTransfer(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (transactions.Transfer, error) {
	if r.transferErr != nil {
		return transactions.Transfer{}, r.transferErr
	}
	if r.currentTransfer.ID == uuid.Nil {
		return transactions.Transfer{}, transactions.ErrTransferNotFound
	}
	return r.currentTransfer, nil
}

func (r *repositoryFake) UpdateTransfer(_ context.Context, transfer transactions.Transfer) error {
	r.transfer = transfer
	return r.transferErr
}

func (r *repositoryFake) DeleteTransfer(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return r.transferErr
}

func (r *repositoryFake) Create(_ context.Context, tx transactions.Transaction) error {
	r.created = tx
	return nil
}

func (r *repositoryFake) Get(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (transactions.Transaction, error) {
	r.getCalled = true
	if r.current.ID == uuid.Nil {
		return transactions.Transaction{}, transactions.ErrNotFound
	}
	return r.current, nil
}

func (r *repositoryFake) Update(_ context.Context, tx transactions.Transaction) error {
	r.updated = tx
	return nil
}

func (r *repositoryFake) Delete(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	time.Time,
) error {
	return nil
}

type accountQueriesFake struct{ account accounts.AccountView }

func (f accountQueriesFake) Get(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (accounts.AccountView, error) {
	if f.account.Currency.Code == "" {
		f.account.Currency.Code = "USD"
	}
	return f.account, nil
}

type categoryQueriesFake struct{ category categories.Category }

func (f categoryQueriesFake) Get(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (categories.Category, error) {
	return f.category, nil
}

type txManagerFake struct{ called bool }

func (m *txManagerFake) WithinTransaction(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	m.called = true
	return fn(ctx)
}

func TestCreatePersistsExactCentsAndUserScope(t *testing.T) {
	categoryID, userID := uuid.New(), uuid.New()
	repository := &repositoryFake{}
	txManager := &txManagerFake{}
	service := transactions.NewCommands(
		repository, accountQueriesFake{},
		categoryQueriesFake{category: categories.Category{Type: categories.Expense}},
		txManager,
		id.GeneratorFunc(id.New),
		clock.SourceFunc(clock.Now),
	)
	occurred := time.Date(2026, 7, 12, 12, 0, 0, 0, time.FixedZone("local", 7200))
	_, err := service.Create(
		context.Background(),
		userID,
		transactions.Input{
			AccountID:   uuid.New(),
			CategoryID:  categoryID,
			Type:        "expense",
			Amount:      "12.34",
			OccurredAt:  occurred,
			Description: " Lunch ",
		},
	)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !txManager.called || repository.created.UserID != userID ||
		repository.created.AmountCents != 1234 ||
		repository.created.Description != "Lunch" ||
		!repository.created.OccurredAt.Equal(occurred.UTC()) {
		t.Fatalf("created transaction = %#v", repository.created)
	}
}

func TestCreateRejectsCategoryTypeMismatch(t *testing.T) {
	repository := &repositoryFake{}
	service := transactions.NewCommands(
		repository, accountQueriesFake{},
		categoryQueriesFake{category: categories.Category{Type: categories.Income}},
		&txManagerFake{},
		id.GeneratorFunc(id.New),
		clock.SourceFunc(clock.Now),
	)
	_, err := service.Create(
		context.Background(),
		uuid.New(),
		transactions.Input{
			AccountID:  uuid.New(),
			CategoryID: uuid.New(),
			Type:       "expense",
			Amount:     "1.00",
			OccurredAt: time.Now(),
		},
	)
	if !errors.Is(err, transactions.ErrCategoryType) {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestCreateRejectsActivityBeforeAccountOpening(t *testing.T) {
	opening := time.Date(2026, time.July, 31, 0, 0, 0, 0, time.UTC)
	service := transactions.NewCommands(
		&repositoryFake{},
		accountQueriesFake{
			account: accounts.AccountView{
				Currency:         accounts.CurrencyView{Code: "USD"},
				OpeningBalanceAt: opening,
			},
		},
		categoryQueriesFake{category: categories.Category{Type: categories.Expense}},
		&txManagerFake{},
		id.GeneratorFunc(id.New),
		clock.SourceFunc(clock.Now),
	)
	_, err := service.Create(context.Background(), uuid.New(), transactions.Input{
		AccountID:  uuid.New(),
		CategoryID: uuid.New(),
		Type:       "expense",
		Amount:     "1.00",
		OccurredAt: opening.Add(-time.Second),
	})
	if !errors.Is(err, transactions.ErrBeforeAccountOpening) {
		t.Fatalf("expected opening-baseline error, got %v", err)
	}
}

func TestUpdateLoadsWriteModelAndPreservesCreationTime(t *testing.T) {
	userID, transactionID, accountID, categoryID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	createdAt := time.Date(2026, time.July, 1, 8, 0, 0, 0, time.UTC)
	repository := &repositoryFake{current: transactions.Transaction{
		ID: transactionID, UserID: userID, AccountID: accountID, CategoryID: categoryID,
		Type: transactions.Expense, AmountCents: 100, OccurredAt: createdAt, CreatedAt: createdAt,
	}}
	service := transactions.NewCommands(
		repository,
		accountQueriesFake{
			account: accounts.AccountView{
				Currency:         accounts.CurrencyView{Code: "USD"},
				OpeningBalanceAt: createdAt,
			},
		},
		categoryQueriesFake{category: categories.Category{Type: categories.Expense}},
		&txManagerFake{},
		id.GeneratorFunc(id.New),
		clock.SourceFunc(clock.Now),
	)

	err := service.Update(context.Background(), userID, transactionID, transactions.Input{
		AccountID: accountID, CategoryID: categoryID, Type: "expense", Amount: "2.50",
		OccurredAt: createdAt.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !repository.getCalled || repository.updated.CreatedAt != createdAt ||
		repository.updated.AmountCents != 250 {
		t.Fatalf("unexpected write model update: %+v", repository.updated)
	}
}
