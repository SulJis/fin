package memory

import (
	"context"
	"testing"

	currencyQuery "github.com/suljis/fin/internal/query/currency"
)

func TestCurrenciesQueryRepoListReturnsAvailableItemsWhenPageSizeExceedsTotal(t *testing.T) {
	store, err := NewStore()
	if err != nil {
		t.Fatalf("create store: %v", err)
	}

	repo := NewCurrenciesQueryRepo(store)

	result, err := repo.List(context.Background(), currencyQuery.ListCurrenciesQuery{
		Page:     1,
		PageSize: 20,
	})
	if err != nil {
		t.Fatalf("list currencies: %v", err)
	}

	if result.Total != 3 {
		t.Fatalf("expected total 3, got %d", result.Total)
	}

	if len(result.Currencies) != 3 {
		t.Fatalf("expected 3 currencies on first page, got %d", len(result.Currencies))
	}

	if result.Page != 1 {
		t.Fatalf("expected page 1, got %d", result.Page)
	}

	if result.PageSize != 20 {
		t.Fatalf("expected page size 20, got %d", result.PageSize)
	}
}
