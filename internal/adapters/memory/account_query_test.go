package memory

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	domainaccount "github.com/suljis/fin/internal/domain/account"
	"github.com/suljis/fin/internal/domain/currency"
)

func TestAccountQueryRepoListReturnsFirstPageItems(t *testing.T) {
	store, err := NewStore()
	if err != nil {
		t.Fatalf("create store: %v", err)
	}
	currencyUUID := uuid.New()
	store.currencies[currencyUUID] = currency.Currency{
		UUID:   currencyUUID,
		Code:   "USD",
		Name:   "US Dollar",
		Symbol: "$",
	}

	for index := range 5 {
		account, err := domainaccount.NewAccount(fmt.Sprintf("Account %d", index+1), currencyUUID)
		if err != nil {
			t.Fatalf("create account: %v", err)
		}
		store.accounts[account.UUID()] = *account
	}

	repo := NewAccountQueryRepo(store)

	result, err := repo.List(context.Background(), 1, 20)
	if err != nil {
		t.Fatalf("list accounts: %v", err)
	}

	if result.Total != 5 {
		t.Fatalf("expected total 5, got %d", result.Total)
	}

	if len(result.Accounts) != 5 {
		t.Fatalf("expected 5 accounts on first page, got %d", len(result.Accounts))
	}

	if result.Page != 1 {
		t.Fatalf("expected page 1, got %d", result.Page)
	}

	if result.PageSize != 20 {
		t.Fatalf("expected page size 20, got %d", result.PageSize)
	}
}
