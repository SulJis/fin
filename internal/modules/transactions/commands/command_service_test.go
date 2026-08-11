package commands_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
	accountqueries "github.com/suljis/fin/internal/modules/accounts/queries"
	"github.com/suljis/fin/internal/modules/categories"
	categoryqueries "github.com/suljis/fin/internal/modules/categories/queries"
	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/modules/transactions/commands"
	"github.com/suljis/fin/internal/pagination"
)

type repositoryFake struct {
	created transactions.Transaction
}

func (r *repositoryFake) Create(_ context.Context, tx transactions.Transaction) error {
	r.created = tx
	return nil
}

func (r *repositoryFake) Get(context.Context, uuid.UUID, uuid.UUID) (transactions.View, error) {
	return transactions.View{}, transactions.ErrNotFound
}

func (r *repositoryFake) List(context.Context, uuid.UUID, transactions.Filter, pagination.Page) (pagination.Result[transactions.View], error) {
	return pagination.Result[transactions.View]{}, nil
}

func (r *repositoryFake) ListAccountActivity(context.Context, uuid.UUID, uuid.UUID, pagination.Page) (pagination.Result[transactions.View], error) {
	return pagination.Result[transactions.View]{}, nil
}
func (r *repositoryFake) Update(context.Context, transactions.Transaction) error        { return nil }
func (r *repositoryFake) Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error { return nil }

type accountQueriesFake struct{ account accountqueries.AccountView }

func (f accountQueriesFake) Get(context.Context, uuid.UUID, uuid.UUID) (accountqueries.AccountView, error) {
	if f.account.Currency.Code == "" {
		f.account.Currency.Code = "USD"
	}
	return f.account, nil
}

type categoryQueriesFake struct{ category categoryqueries.Category }

func (f categoryQueriesFake) Get(context.Context, uuid.UUID, uuid.UUID) (categoryqueries.Category, error) {
	return f.category, nil
}

type txManagerFake struct{ called bool }

func (m *txManagerFake) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	m.called = true
	return fn(ctx)
}

func TestCreatePersistsExactCentsAndUserScope(t *testing.T) {
	categoryID, userID := uuid.New(), uuid.New()
	repository := &repositoryFake{}
	txManager := &txManagerFake{}
	service := commands.NewService(
		repository, accountQueriesFake{},
		categoryQueriesFake{category: categories.Category{Type: categories.Expense}},
		txManager,
		id.GeneratorFunc(id.New),
		clock.SourceFunc(clock.Now),
	)
	occurred := time.Date(2026, 7, 12, 12, 0, 0, 0, time.FixedZone("local", 7200))
	_, err := service.Create(context.Background(), userID, transactions.Input{AccountID: uuid.New(), CategoryID: categoryID, Type: "expense", Amount: "12.34", OccurredAt: occurred, Description: " Lunch "})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !txManager.called || repository.created.UserID != userID || repository.created.AmountCents != 1234 || repository.created.Description != "Lunch" || !repository.created.OccurredAt.Equal(occurred.UTC()) {
		t.Fatalf("created transaction = %#v", repository.created)
	}
}

func TestCreateRejectsCategoryTypeMismatch(t *testing.T) {
	repository := &repositoryFake{}
	service := commands.NewService(
		repository, accountQueriesFake{},
		categoryQueriesFake{category: categories.Category{Type: categories.Income}},
		&txManagerFake{},
		id.GeneratorFunc(id.New),
		clock.SourceFunc(clock.Now),
	)
	_, err := service.Create(context.Background(), uuid.New(), transactions.Input{AccountID: uuid.New(), CategoryID: uuid.New(), Type: "expense", Amount: "1.00", OccurredAt: time.Now()})
	if !errors.Is(err, transactions.ErrCategoryType) {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestCreateRejectsActivityBeforeAccountOpening(t *testing.T) {
	opening := time.Date(2026, time.July, 31, 0, 0, 0, 0, time.UTC)
	service := commands.NewService(
		&repositoryFake{},
		accountQueriesFake{account: accounts.AccountView{Currency: accounts.CurrencyView{Code: "USD"}, OpeningBalanceAt: opening}},
		categoryQueriesFake{category: categories.Category{Type: categories.Expense}},
		&txManagerFake{}, id.GeneratorFunc(id.New), clock.SourceFunc(clock.Now),
	)
	_, err := service.Create(context.Background(), uuid.New(), transactions.Input{
		AccountID: uuid.New(), CategoryID: uuid.New(), Type: "expense", Amount: "1.00", OccurredAt: opening.Add(-time.Second),
	})
	if !errors.Is(err, transactions.ErrBeforeAccountOpening) {
		t.Fatalf("expected opening-baseline error, got %v", err)
	}
}
