package commands_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/modules/categories/commands"
	"github.com/suljis/fin/internal/pagination"
)

type categoryRepositoryFake struct{ created categories.Category }

type txManagerFake struct{}

func (txManagerFake) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func (r *categoryRepositoryFake) Create(_ context.Context, value categories.Category) error {
	r.created = value
	return nil
}

func (r *categoryRepositoryFake) Get(_ context.Context, userID, id uuid.UUID) (categories.Category, error) {
	return categories.Category{ID: id, UserID: userID, Name: "Old", Type: categories.Expense}, nil
}

func (r *categoryRepositoryFake) List(_ context.Context, _ uuid.UUID, page pagination.Page) (pagination.Result[categories.Category], error) {
	return pagination.Result[categories.Category]{Page: page}, nil
}

func (r *categoryRepositoryFake) Update(_ context.Context, value categories.Category) error {
	r.created = value
	return nil
}

func (r *categoryRepositoryFake) Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

func TestCreateNormalizesAndScopesCategory(t *testing.T) {
	repository := &categoryRepositoryFake{}
	service := commands.NewService(repository, txManagerFake{}, id.GeneratorFunc(id.New), clock.SourceFunc(clock.Now))
	userID := uuid.New()
	_, err := service.Create(context.Background(), userID, "  Groceries  ", " EXPENSE ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if repository.created.UserID != userID || repository.created.Name != "Groceries" || repository.created.Type != categories.Expense {
		t.Fatalf("created category = %#v", repository.created)
	}
}
