package transactions_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/modules/transactions"
)

type transferAccountQueriesFake struct {
	accounts map[uuid.UUID]accounts.AccountView
}

func (f transferAccountQueriesFake) Get(
	_ context.Context,
	_ uuid.UUID,
	id uuid.UUID,
) (accounts.AccountView, error) {
	account, ok := f.accounts[id]
	if !ok {
		return accounts.AccountView{}, accounts.ErrNotFound
	}
	return account, nil
}

func TestCreateTransferPersistsExactMovementsAndDestinationCommission(t *testing.T) {
	sourceID, destinationID, categoryID, userID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, time.August, 12, 12, 0, 0, 0, time.UTC)
	repository := &repositoryFake{}
	manager := &txManagerFake{}
	service := transactions.NewCommands(
		repository,
		transferAccountQueriesFake{accounts: map[uuid.UUID]accounts.AccountView{
			sourceID: {
				UUID: sourceID, Currency: accounts.CurrencyView{Code: "USD"}, OpeningBalanceAt: now.Add(-time.Hour),
			},
			destinationID: {
				UUID: destinationID, Currency: accounts.CurrencyView{Code: "EUR"}, OpeningBalanceAt: now.Add(-time.Hour),
			},
		}},
		categoryQueriesFake{category: categories.Category{ID: categoryID, Type: categories.Expense}},
		manager,
		id.GeneratorFunc(id.New),
		clock.SourceFunc(func() time.Time { return now }),
	)

	_, err := service.CreateTransfer(context.Background(), userID, transactions.TransferInput{
		SourceAccountID: sourceID, DestinationAccountID: destinationID,
		SourceAmount: "100.00", DestinationAmount: "92.35", ExchangeRate: "0.9235",
		CommissionSide: "destination", CommissionAmount: "1.25",
		CommissionCategoryID: categoryID, OccurredAt: now, Description: " Reserve ",
	})
	if err != nil {
		t.Fatal(err)
	}
	transfer := repository.transfer
	if !manager.called || transfer.Source.AmountCents != 10000 ||
		transfer.Destination.AmountCents != 9235 || transfer.ExchangeRate != "0.9235" ||
		transfer.Description != "Reserve" || transfer.Commission == nil ||
		transfer.Commission.AccountID != destinationID || transfer.Commission.AmountCents != 125 ||
		transfer.Commission.CategoryID != categoryID {
		t.Fatalf("unexpected transfer: %+v", transfer)
	}
}

func TestCreateTransferEnforcesCurrencyAndRateInvariants(t *testing.T) {
	sourceID, destinationID := uuid.New(), uuid.New()
	now := time.Date(2026, time.August, 12, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name, sourceCurrency, destinationCurrency, sourceAmount, destinationAmount, rate string
		want                                                                             error
	}{
		{name: "same currency rejects rate", sourceCurrency: "USD", destinationCurrency: "USD", sourceAmount: "10.00", destinationAmount: "10.00", rate: "1", want: transactions.ErrUnexpectedRate},
		{name: "different currency requires two values", sourceCurrency: "USD", destinationCurrency: "EUR", sourceAmount: "10.00", want: transactions.ErrTransferValues},
		{name: "destination must match rounded rate", sourceCurrency: "USD", destinationCurrency: "EUR", sourceAmount: "10.00", destinationAmount: "9.01", rate: "0.9", want: transactions.ErrDestinationAmount},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := transactions.NewCommands(
				&repositoryFake{},
				transferAccountQueriesFake{accounts: map[uuid.UUID]accounts.AccountView{
					sourceID:      {UUID: sourceID, Currency: accounts.CurrencyView{Code: test.sourceCurrency}, OpeningBalanceAt: now.Add(-time.Hour)},
					destinationID: {UUID: destinationID, Currency: accounts.CurrencyView{Code: test.destinationCurrency}, OpeningBalanceAt: now.Add(-time.Hour)},
				}},
				categoryQueriesFake{}, &txManagerFake{}, id.GeneratorFunc(id.New),
				clock.SourceFunc(func() time.Time { return now }),
			)
			_, err := service.CreateTransfer(context.Background(), uuid.New(), transactions.TransferInput{
				SourceAccountID: sourceID, DestinationAccountID: destinationID,
				SourceAmount: test.sourceAmount, DestinationAmount: test.destinationAmount,
				ExchangeRate: test.rate, OccurredAt: now,
			})
			if !errors.Is(err, test.want) {
				t.Fatalf("CreateTransfer() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestCreateTransferDerivesMissingCrossCurrencyValue(t *testing.T) {
	sourceID, destinationID := uuid.New(), uuid.New()
	now := time.Date(2026, time.August, 12, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name, sourceAmount, destinationAmount, rate string
		wantSource, wantDestination                 int64
		wantRate                                    string
	}{
		{name: "destination from source and rate", sourceAmount: "100.00", rate: "0.9235", wantSource: 10000, wantDestination: 9235, wantRate: "0.9235"},
		{name: "rate from both amounts", sourceAmount: "100.00", destinationAmount: "92.35", wantSource: 10000, wantDestination: 9235, wantRate: "0.9235"},
		{name: "source from destination and rate", destinationAmount: "92.35", rate: "0.9235", wantSource: 10000, wantDestination: 9235, wantRate: "0.9235"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &repositoryFake{}
			service := transactions.NewCommands(
				repository,
				transferAccountQueriesFake{accounts: map[uuid.UUID]accounts.AccountView{
					sourceID:      {UUID: sourceID, Currency: accounts.CurrencyView{Code: "USD"}, OpeningBalanceAt: now.Add(-time.Hour)},
					destinationID: {UUID: destinationID, Currency: accounts.CurrencyView{Code: "EUR"}, OpeningBalanceAt: now.Add(-time.Hour)},
				}},
				categoryQueriesFake{}, &txManagerFake{}, id.GeneratorFunc(id.New),
				clock.SourceFunc(func() time.Time { return now }),
			)
			_, err := service.CreateTransfer(context.Background(), uuid.New(), transactions.TransferInput{
				SourceAccountID: sourceID, DestinationAccountID: destinationID,
				SourceAmount: test.sourceAmount, DestinationAmount: test.destinationAmount,
				ExchangeRate: test.rate, OccurredAt: now,
			})
			if err != nil {
				t.Fatal(err)
			}
			transfer := repository.transfer
			if transfer.Source.AmountCents != test.wantSource ||
				transfer.Destination.AmountCents != test.wantDestination ||
				transfer.ExchangeRate != test.wantRate {
				t.Fatalf("unexpected derived transfer: %+v", transfer)
			}
		})
	}
}

func TestCreateTransferSameCurrencyNeedsOneAmount(t *testing.T) {
	sourceID, destinationID := uuid.New(), uuid.New()
	now := time.Date(2026, time.August, 12, 12, 0, 0, 0, time.UTC)
	repository := &repositoryFake{}
	service := transactions.NewCommands(
		repository,
		transferAccountQueriesFake{accounts: map[uuid.UUID]accounts.AccountView{
			sourceID:      {UUID: sourceID, Currency: accounts.CurrencyView{Code: "USD"}, OpeningBalanceAt: now.Add(-time.Hour)},
			destinationID: {UUID: destinationID, Currency: accounts.CurrencyView{Code: "USD"}, OpeningBalanceAt: now.Add(-time.Hour)},
		}},
		categoryQueriesFake{}, &txManagerFake{}, id.GeneratorFunc(id.New),
		clock.SourceFunc(func() time.Time { return now }),
	)
	_, err := service.CreateTransfer(context.Background(), uuid.New(), transactions.TransferInput{
		SourceAccountID: sourceID, DestinationAccountID: destinationID,
		SourceAmount: "10.00", OccurredAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repository.transfer.Source.AmountCents != 1000 || repository.transfer.Destination.AmountCents != 1000 {
		t.Fatalf("unexpected same-currency transfer: %+v", repository.transfer)
	}
}

func TestCreateTransferRoundsHalfUpToDestinationCent(t *testing.T) {
	sourceID, destinationID := uuid.New(), uuid.New()
	now := time.Date(2026, time.August, 12, 12, 0, 0, 0, time.UTC)
	repository := &repositoryFake{}
	service := transactions.NewCommands(
		repository,
		transferAccountQueriesFake{accounts: map[uuid.UUID]accounts.AccountView{
			sourceID:      {UUID: sourceID, Currency: accounts.CurrencyView{Code: "USD"}, OpeningBalanceAt: now.Add(-time.Hour)},
			destinationID: {UUID: destinationID, Currency: accounts.CurrencyView{Code: "EUR"}, OpeningBalanceAt: now.Add(-time.Hour)},
		}},
		categoryQueriesFake{}, &txManagerFake{}, id.GeneratorFunc(id.New),
		clock.SourceFunc(func() time.Time { return now }),
	)
	_, err := service.CreateTransfer(context.Background(), uuid.New(), transactions.TransferInput{
		SourceAccountID: sourceID, DestinationAccountID: destinationID,
		SourceAmount: "0.01", DestinationAmount: "0.01", ExchangeRate: "0.5", OccurredAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repository.transfer.Destination.AmountCents != 1 {
		t.Fatalf("destination cents = %d", repository.transfer.Destination.AmountCents)
	}
}
