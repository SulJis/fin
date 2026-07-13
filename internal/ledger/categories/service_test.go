package categories_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/ledger/categories"
)

func TestCreateNormalizesAndScopesCategory(t *testing.T) {
	repository := &categoryRepositoryFake{}
	service := categories.NewService(repository)
	userID := uuid.New()
	_, err := service.Create(context.Background(), userID, "  Groceries  ", " EXPENSE ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if repository.created.UserID != userID || repository.created.Name != "Groceries" || repository.created.Type != categories.Expense {
		t.Fatalf("created category = %#v", repository.created)
	}
}
