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
		CurrencyUUID: uuid.New(),
	}

	store := memory.NewStore()
	repo := memory.NewAccountRepository(store)
	handler := NewCommandHandler(repo, &memory.TxManager{})
	err := handler.CreateAccount(context.Background(), command)
	if err != nil {
		t.Fatalf("failed to handle create account command: %v", err)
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
}
