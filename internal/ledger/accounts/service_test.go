package accounts_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/ledger/accounts"
)

type repositoryFake struct {
	account               accounts.Account
	err                   error
	added, saved, removed bool
}

func (f *repositoryFake) Add(
	_ context.Context,
	account accounts.Account,
) (accounts.Account, error) {
	f.added = true
	f.account = account
	return account, f.err
}

func (f *repositoryFake) Get(context.Context, uuid.UUID) (accounts.Account, error) {
	return f.account, f.err
}

func (f *repositoryFake) Save(
	_ context.Context,
	account accounts.Account,
) (accounts.Account, error) {
	f.saved = true
	f.account = account
	return account, f.err
}

func (f *repositoryFake) Remove(_ context.Context, account accounts.Account) error {
	f.removed = true
	f.account = account
	return f.err
}

func TestServiceCreatesAndAddsAccount(t *testing.T) {
	id := uuid.New()
	now := time.Date(2026, time.July, 11, 10, 0, 0, 0, time.UTC)
	repository := &repositoryFake{}
	service := accounts.NewCommandService(
		repository,
		accounts.WithIDGenerator(func() uuid.UUID { return id }),
		accounts.WithClock(func() time.Time { return now }),
	)
	createdID, err := service.Create(context.Background(), " Cash ", " usd ")
	if err != nil {
		t.Fatal(err)
	}
	if !repository.added || createdID != id || repository.account.Name() != "Cash" {
		t.Fatalf("unexpected account: %+v", repository.account)
	}
}

func TestServiceLoadsChangesAndSavesAccount(t *testing.T) {
	id := uuid.New()
	account, _ := accounts.New(id, "Cash", "USD", time.Now())
	repository := &repositoryFake{account: account}
	service := accounts.NewCommandService(repository)
	if err := service.Rename(context.Background(), id, " Reserve "); err != nil {
		t.Fatal(err)
	}
	if !repository.saved || repository.account.Name() != "Reserve" {
		t.Fatal("expected changed account to be saved")
	}
}

func TestServiceDoesNotSaveInvalidRename(t *testing.T) {
	id := uuid.New()
	account, _ := accounts.New(id, "Cash", "USD", time.Now())
	repository := &repositoryFake{account: account}
	err := accounts.NewCommandService(repository).Rename(context.Background(), id, " ")
	if !errors.Is(err, accounts.ErrInvalidName) || repository.saved {
		t.Fatalf("unexpected result: %v", err)
	}
}

func TestServiceLoadsThenRemovesAccount(t *testing.T) {
	id := uuid.New()
	account, _ := accounts.New(id, "Cash", "USD", time.Now())
	repository := &repositoryFake{account: account}
	if err := accounts.NewCommandService(repository).Delete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if !repository.removed {
		t.Fatal("expected account removal")
	}
}
