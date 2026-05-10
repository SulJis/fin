package account

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/adapters/memory"
)

func TestCreateAccountCommand(t *testing.T) {
	command := CreateAccountCommand{
		Name:         "Test Account",
		CurrencyCode: "USD",
	}

	store, err := memory.NewStore()
	if err != nil {
		t.Fatalf("create store: %v", err)
	}
	repo := memory.NewAccountRepository(store)
	currencyRepo := memory.NewCurrencyRepository(store)
	handler := NewCommandHandler(repo, currencyRepo, &memory.TxManager{})
	result, err := handler.CreateAccount(context.Background(), command)
	if err != nil {
		t.Fatalf("failed to handle create account command: %v", err)
	}
	if result.AccountUUID == uuid.Nil {
		t.Fatalf("created account UUID is empty")
	}

	account, err := repo.FindByName(context.Background(), command.Name)
	if err != nil {
		t.Fatalf("failed to find account: %v", err)
	}
	if account == nil {
		t.Fatalf("account not found")
	}
	if account.Name() != command.Name {
		t.Fatalf("account name does not match")
	}

	if account.CurrencyUUID() == uuid.Nil {
		t.Fatalf("currency UUID was not resolved")
	}
	if account.UUID() != result.AccountUUID {
		t.Fatalf("account UUID does not match result")
	}
}
