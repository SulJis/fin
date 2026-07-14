package commands_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	identifiers "github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/accounts/commands"
)

type repositoryFake struct {
	account               accounts.Account
	err                   error
	added, saved, removed bool
}

type txManagerFake struct{}

func (txManagerFake) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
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
	service := commands.NewService(
		repository,
		txManagerFake{},
		identifiers.GeneratorFunc(func() uuid.UUID { return id }),
		clock.SourceFunc(func() time.Time { return now }),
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
	service := commands.NewService(repository, txManagerFake{}, identifiers.GeneratorFunc(identifiers.New), clock.SourceFunc(clock.Now))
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
	err := commands.NewService(repository, txManagerFake{}, identifiers.GeneratorFunc(identifiers.New), clock.SourceFunc(clock.Now)).Rename(context.Background(), id, " ")
	if !errors.Is(err, accounts.ErrInvalidName) || repository.saved {
		t.Fatalf("unexpected result: %v", err)
	}
}

func TestServiceLoadsThenRemovesAccount(t *testing.T) {
	id := uuid.New()
	account, _ := accounts.New(id, "Cash", "USD", time.Now())
	repository := &repositoryFake{account: account}
	if err := commands.NewService(repository, txManagerFake{}, identifiers.GeneratorFunc(identifiers.New), clock.SourceFunc(clock.Now)).Delete(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if !repository.removed {
		t.Fatal("expected account removal")
	}
}
