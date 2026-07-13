package transactions_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/ledger/categories"
	"github.com/suljis/fin/internal/ledger/transactions"
	"github.com/suljis/fin/internal/pagination"
)

type repositoryFake struct {
	category categories.Category
	created  transactions.Transaction
}

func (r *repositoryFake) CurrencyCode(context.Context, uuid.UUID) (string, error) { return "USD", nil }
func (r *repositoryFake) Category(context.Context, uuid.UUID, uuid.UUID) (categories.Category, error) {
	return r.category, nil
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
func (r *repositoryFake) Update(context.Context, transactions.Transaction) error        { return nil }
func (r *repositoryFake) Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error { return nil }

func TestCreatePersistsExactCentsAndUserScope(t *testing.T) {
	categoryID, userID := uuid.New(), uuid.New()
	repository := &repositoryFake{category: categories.Category{ID: categoryID, UserID: userID, Type: categories.Expense}}
	service := transactions.NewService(repository)
	occurred := time.Date(2026, 7, 12, 12, 0, 0, 0, time.FixedZone("local", 7200))
	_, err := service.Create(context.Background(), userID, transactions.Input{AccountID: uuid.New(), CategoryID: categoryID, Type: "expense", Amount: "12.34", OccurredAt: occurred, Description: " Lunch "})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if repository.created.UserID != userID || repository.created.AmountCents != 1234 || repository.created.Description != "Lunch" || !repository.created.OccurredAt.Equal(occurred.UTC()) {
		t.Fatalf("created transaction = %#v", repository.created)
	}
}

func TestCreateRejectsCategoryTypeMismatch(t *testing.T) {
	repository := &repositoryFake{category: categories.Category{Type: categories.Income}}
	service := transactions.NewService(repository)
	_, err := service.Create(context.Background(), uuid.New(), transactions.Input{AccountID: uuid.New(), CategoryID: uuid.New(), Type: "expense", Amount: "1.00", OccurredAt: time.Now()})
	if !errors.Is(err, transactions.ErrCategoryType) {
		t.Fatalf("Create() error = %v", err)
	}
}
