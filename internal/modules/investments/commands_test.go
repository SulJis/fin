package investments_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/currency"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/investments"
)

type transactionContextKey struct{}

type transactionManagerFake struct{ called bool }

func (f *transactionManagerFake) WithinTransaction(ctx context.Context, callback func(context.Context) error) error {
	f.called = true
	return callback(context.WithValue(ctx, transactionContextKey{}, true))
}

type accountQueriesFake struct{ account accounts.AccountView }

func (f accountQueriesFake) Get(context.Context, uuid.UUID, uuid.UUID) (accounts.AccountView, error) {
	return f.account, nil
}

type writeRepositoryFake struct {
	createdPosition        investments.Position
	createdPayments        []investments.Payment
	createdMovement        *investments.LedgerMovement
	usedTransactionContext bool
}

func (f *writeRepositoryFake) Create(ctx context.Context, position investments.Position, payments []investments.Payment, movement *investments.LedgerMovement) error {
	f.createdPosition, f.createdPayments, f.createdMovement = position, payments, movement
	f.usedTransactionContext, _ = ctx.Value(transactionContextKey{}).(bool)
	return nil
}

func (*writeRepositoryFake) GetForUpdate(context.Context, uuid.UUID, uuid.UUID) (investments.Position, error) {
	return investments.Position{}, nil
}
func (*writeRepositoryFake) Update(context.Context, investments.Position) error { return nil }
func (*writeRepositoryFake) ReplaceFundingMovement(context.Context, uuid.UUID, uuid.UUID, time.Time, *investments.LedgerMovement) error {
	return nil
}

func (*writeRepositoryFake) Archive(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

func (*writeRepositoryFake) ReplaceFutureGeneratedPayments(context.Context, uuid.UUID, uuid.UUID, time.Time, []investments.Payment) error {
	return nil
}
func (*writeRepositoryFake) AddPayment(context.Context, investments.Payment) error { return nil }
func (*writeRepositoryFake) GetPaymentForUpdate(context.Context, uuid.UUID, uuid.UUID) (investments.Payment, error) {
	return investments.Payment{}, nil
}

func (*writeRepositoryFake) UpdatePayment(context.Context, investments.Payment, *investments.LedgerMovement) error {
	return nil
}

func (*writeRepositoryFake) UpdatePaymentTerms(context.Context, investments.Payment) error {
	return nil
}

func (*writeRepositoryFake) ReversePayment(context.Context, investments.Payment, time.Time) error {
	return nil
}
func (*writeRepositoryFake) AddQuote(context.Context, investments.Quote) error { return nil }

func TestCreatePositionUsesTransactionContextAndCreatesFundingMovement(t *testing.T) {
	now := time.Date(2026, time.August, 12, 9, 30, 0, 0, time.UTC)
	userID, accountID := uuid.New(), uuid.New()
	repository := &writeRepositoryFake{}
	manager := &transactionManagerFake{}
	commands := investments.NewCommands(
		repository,
		accountQueriesFake{account: accounts.AccountView{UUID: accountID, Currency: currency.View{Code: "UAH"}}},
		nil,
		manager,
		id.GeneratorFunc(uuid.New),
		clock.SourceFunc(func() time.Time { return now }),
	)

	positionID, err := commands.Create(context.Background(), userID, investments.PositionInput{
		Type: string(investments.Deposit), Name: "Emergency deposit", CurrencyCode: "UAH",
		OpenedOn: "2026-08-12", MaturityOn: "2027-08-12", Principal: "10000.00",
		AnnualRate: "12", PaymentFrequencyMonths: 12, AcquisitionValue: "10000.00",
		FundingAccountID: accountID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !manager.called || !repository.usedTransactionContext {
		t.Fatal("create did not propagate the transaction context")
	}
	if repository.createdPosition.ID != positionID || len(repository.createdPayments) != 2 {
		t.Fatalf("unexpected persisted position: %+v, payments=%d", repository.createdPosition, len(repository.createdPayments))
	}
	if repository.createdMovement == nil || repository.createdMovement.Role != "funding" ||
		repository.createdMovement.AccountID != accountID || repository.createdMovement.AmountCents != 1_000_000 {
		t.Fatalf("unexpected funding movement: %+v", repository.createdMovement)
	}
}

var _ investments.WriteRepository = (*writeRepositoryFake)(nil)
