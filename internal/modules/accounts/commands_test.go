package accounts_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	identifiers "github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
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

func (f *repositoryFake) Get(context.Context, uuid.UUID, uuid.UUID) (accounts.Account, error) {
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
	service := accounts.NewCommands(
		repository,
		txManagerFake{},
		identifiers.GeneratorFunc(func() uuid.UUID { return id }),
		clock.SourceFunc(func() time.Time { return now }),
	)
	userID := uuid.New()
	createdID, err := service.Create(
		context.Background(),
		userID,
		accounts.CreateInput{
			Name:              " Cash ",
			CurrencyCode:      " usd ",
			Type:              "checking",
			OpeningBalanceAt:  now,
			IncludeInPosition: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !repository.added || createdID != id || repository.account.Name() != "Cash" ||
		repository.account.UserID() != userID {
		t.Fatalf("unexpected account: %+v", repository.account)
	}
}

func TestServiceLoadsChangesAndSavesAccount(t *testing.T) {
	id := uuid.New()
	userID := uuid.New()
	now := time.Date(2026, time.August, 11, 9, 0, 0, 0, time.UTC)
	account, _ := accounts.NewOwned(
		id,
		userID,
		accounts.CreateInput{
			Name:              "Cash",
			CurrencyCode:      "USD",
			Type:              "cash",
			OpeningBalanceAt:  now,
			IncludeInPosition: true,
		},
		now,
	)
	repository := &repositoryFake{account: account}
	service := accounts.NewCommands(
		repository,
		txManagerFake{},
		identifiers.GeneratorFunc(identifiers.New),
		clock.SourceFunc(clock.Now),
	)
	if err := service.Update(
		context.Background(),
		userID,
		id,
		accounts.UpdateInput{Name: " Reserve ", Type: "savings", IncludeInPosition: true},
	); err != nil {
		t.Fatal(err)
	}
	if !repository.saved || repository.account.Name() != "Reserve" ||
		repository.account.CurrencyCode() != "USD" || repository.account.OpeningBalanceAt() != now {
		t.Fatal("expected changed account to be saved")
	}
}

func TestServiceDoesNotSaveInvalidRename(t *testing.T) {
	id := uuid.New()
	userID, now := uuid.New(), time.Now()
	account, _ := accounts.NewOwned(
		id,
		userID,
		accounts.CreateInput{
			Name:              "Cash",
			CurrencyCode:      "USD",
			Type:              "cash",
			OpeningBalanceAt:  now,
			IncludeInPosition: true,
		},
		now,
	)
	repository := &repositoryFake{account: account}
	commands := accounts.NewCommands(
		repository, txManagerFake{}, identifiers.GeneratorFunc(identifiers.New),
		clock.SourceFunc(clock.Now),
	)
	err := commands.Update(
		context.Background(), userID, id, accounts.UpdateInput{Name: " ", Type: "cash"},
	)
	if !errors.Is(err, accounts.ErrInvalidName) || repository.saved {
		t.Fatalf("unexpected result: %v", err)
	}
}

func TestServiceLoadsThenRemovesAccount(t *testing.T) {
	id := uuid.New()
	userID, now := uuid.New(), time.Now()
	account, _ := accounts.NewOwned(
		id,
		userID,
		accounts.CreateInput{
			Name:              "Cash",
			CurrencyCode:      "USD",
			Type:              "cash",
			OpeningBalanceAt:  now,
			IncludeInPosition: true,
		},
		now,
	)
	repository := &repositoryFake{account: account}
	commands := accounts.NewCommands(
		repository, txManagerFake{}, identifiers.GeneratorFunc(identifiers.New),
		clock.SourceFunc(clock.Now),
	)
	if err := commands.Delete(context.Background(), userID, id); err != nil {
		t.Fatal(err)
	}
	if !repository.removed {
		t.Fatal("expected account removal")
	}
}
