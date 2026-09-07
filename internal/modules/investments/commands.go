package investments

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	accounts "github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/money"
	"github.com/suljis/fin/internal/transaction"
)

type AccountQueries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (accounts.AccountView, error)
}

type Commands struct {
	repository WriteRepository
	accounts   AccountQueries
	quotes     QuoteProvider
	txManager  transaction.Manager
	ids        id.Generator
	clock      clock.Source
}

func NewCommands(
	repository WriteRepository,
	accounts AccountQueries,
	quotes QuoteProvider,
	txManager transaction.Manager,
	ids id.Generator,
	clock clock.Source,
) *Commands {
	return &Commands{
		repository: repository,
		accounts:   accounts,
		quotes:     quotes,
		txManager:  txManager,
		ids:        ids,
		clock:      clock,
	}
}

func (s *Commands) Create(
	ctx context.Context,
	userID uuid.UUID,
	input PositionInput,
) (uuid.UUID, error) {
	now := s.clock.Now().UTC()
	position, err := s.buildPosition(ctx, userID, s.ids.New(), input, now, now)
	if err != nil {
		return uuid.Nil, err
	}
	payments, err := GenerateSchedule(position, now, s.ids.New)
	if err != nil {
		return uuid.Nil, err
	}
	var movement *LedgerMovement
	if position.FundingAccountID != uuid.Nil && position.AcquisitionValueCents > 0 {
		movement = fundingMovement(s.ids.New(), position)
	}
	err = s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.repository.Create(txCtx, position, payments, movement)
	})
	return position.ID, err
}

func (s *Commands) Update(
	ctx context.Context,
	userID, positionID uuid.UUID,
	input PositionInput,
) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.repository.GetForUpdate(txCtx, userID, positionID)
		if err != nil {
			return err
		}
		position, err := s.buildPosition(txCtx, userID, positionID, input, current.CreatedAt, now)
		if err != nil {
			return err
		}
		position.Status, position.ArchivedAt = current.Status, current.ArchivedAt
		if err = s.repository.Update(txCtx, position); err != nil {
			return err
		}
		var movement *LedgerMovement
		if position.FundingAccountID != uuid.Nil {
			movement = fundingMovement(s.ids.New(), position)
		}
		if err = s.repository.ReplaceFundingMovement(
			txCtx, userID, positionID, now, movement,
		); err != nil {
			return err
		}
		payments, err := GenerateSchedule(position, now, s.ids.New)
		if err != nil {
			return err
		}
		return s.repository.ReplaceFutureGeneratedPayments(txCtx, userID, positionID, now, payments)
	})
}

func (s *Commands) EditPayment(
	ctx context.Context,
	userID, paymentID uuid.UUID,
	input EditPaymentInput,
) error {
	now := s.clock.Now().UTC()
	payment, err := s.repository.GetPaymentForUpdate(ctx, userID, paymentID)
	if err != nil {
		return err
	}
	if payment.ReceivedAt != nil {
		return ErrAlreadyReceived
	}
	position, err := s.repository.GetForUpdate(ctx, userID, payment.PositionID)
	if err != nil {
		return err
	}
	kind := PaymentKind(strings.ToLower(strings.TrimSpace(input.Kind)))
	if kind != Interest && kind != Coupon && kind != Capitalization && kind != Redemption {
		return ErrInvalidInput
	}
	dueOn, err := parseDate(input.DueOn)
	if err != nil {
		return err
	}
	amount, err := money.Parse(input.ExpectedAmount, position.CurrencyCode)
	if err != nil {
		return ErrInvalidInput
	}
	payment.Kind = kind
	payment.DueOn = dueOn
	payment.ExpectedCents = amount.Cents()
	payment.Edited = true
	payment.UpdatedAt = now
	return s.repository.UpdatePaymentTerms(ctx, payment)
}

func (s *Commands) Archive(ctx context.Context, userID, positionID uuid.UUID) error {
	return s.repository.Archive(ctx, userID, positionID, s.clock.Now().UTC())
}

func (s *Commands) AddPayment(
	ctx context.Context,
	userID, positionID uuid.UUID,
	input PaymentInput,
) error {
	now := s.clock.Now().UTC()
	kind := PaymentKind(strings.ToLower(strings.TrimSpace(input.Kind)))
	if kind != Interest && kind != Coupon && kind != Capitalization && kind != Redemption {
		return ErrInvalidInput
	}
	dueOn, err := parseDate(input.DueOn)
	if err != nil {
		return err
	}
	position, err := s.repository.GetForUpdate(ctx, userID, positionID)
	if err != nil {
		return err
	}
	amount, err := money.Parse(input.ExpectedAmount, position.CurrencyCode)
	if err != nil {
		return ErrInvalidInput
	}
	return s.repository.AddPayment(ctx, Payment{ID: s.ids.New(), UserID: userID, PositionID: positionID, Kind: kind, DueOn: dueOn, ExpectedCents: amount.Cents(), Source: "manual", Edited: true, CreatedAt: now, UpdatedAt: now})
}

func (s *Commands) ReceivePayment(ctx context.Context, userID, paymentID uuid.UUID, input ReceivePaymentInput) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		payment, err := s.repository.GetPaymentForUpdate(txCtx, userID, paymentID)
		if err != nil {
			return err
		}
		if payment.ReceivedAt != nil {
			return ErrAlreadyReceived
		}
		if payment.Kind == Capitalization {
			return ErrInvalidInput
		}
		position, err := s.repository.GetForUpdate(txCtx, userID, payment.PositionID)
		if err != nil {
			return err
		}
		amount, err := money.Parse(input.Amount, position.CurrencyCode)
		if err != nil || input.ReceivedAt.IsZero() {
			return ErrInvalidInput
		}
		var movement *LedgerMovement
		if input.AccountID != uuid.Nil {
			account, accountErr := s.accounts.Get(txCtx, userID, input.AccountID)
			if accountErr != nil || account.Currency.Code != position.CurrencyCode || account.Archived {
				return ErrInvalidInput
			}
			role := "payout"
			if payment.Kind == Redemption {
				role = "redemption"
			}
			movement = &LedgerMovement{ID: s.ids.New(), UserID: userID, PositionID: position.ID, PaymentID: payment.ID, AccountID: input.AccountID, Role: role, AmountCents: amount.Cents(), OccurredAt: input.ReceivedAt.UTC(), Description: position.Name}
			payment.LedgerTransactionID = movement.ID
		}
		payment.ReceivedAt, payment.ReceivedCents, payment.ReceivingAccountID, payment.UpdatedAt = ptrTime(input.ReceivedAt.UTC()), amount.Cents(), input.AccountID, now
		if err = s.repository.UpdatePayment(txCtx, payment, movement); err != nil {
			return err
		}
		if payment.Kind == Redemption {
			position.Status, position.UpdatedAt = Closed, now
			return s.repository.Update(txCtx, position)
		}
		return nil
	})
}

func (s *Commands) ReversePayment(ctx context.Context, userID, paymentID uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		payment, err := s.repository.GetPaymentForUpdate(txCtx, userID, paymentID)
		if err != nil {
			return err
		}
		if payment.ReceivedAt == nil {
			return ErrInvalidInput
		}
		if err = s.repository.ReversePayment(txCtx, payment, now); err != nil {
			return err
		}
		if payment.Kind == Redemption {
			position, positionErr := s.repository.GetForUpdate(txCtx, userID, payment.PositionID)
			if positionErr != nil {
				return positionErr
			}
			position.Status, position.UpdatedAt = Active, now
			return s.repository.Update(txCtx, position)
		}
		return nil
	})
}

func (s *Commands) RecordManualQuote(ctx context.Context, userID, positionID uuid.UUID, input ManualQuoteInput) error {
	position, err := s.repository.GetForUpdate(ctx, userID, positionID)
	if err != nil {
		return err
	}
	if position.Type != ETF {
		return ErrInvalidInput
	}
	price, err := money.Parse(input.Price, position.CurrencyCode)
	if err != nil {
		return ErrInvalidInput
	}
	valuedOn, err := parseDate(input.ValuedOn)
	if err != nil {
		return err
	}
	now := s.clock.Now().UTC()
	return s.repository.AddQuote(ctx, Quote{ID: s.ids.New(), UserID: userID, PositionID: positionID, PriceCents: price.Cents(), ValuedOn: valuedOn, Source: "Manual", Manual: true, CreatedAt: now})
}

func (s *Commands) RefreshQuote(ctx context.Context, userID, positionID uuid.UUID) error {
	if s.quotes == nil {
		return ErrQuoteUnavailable
	}
	position, err := s.repository.GetForUpdate(ctx, userID, positionID)
	if err != nil {
		return err
	}
	if position.Type != ETF {
		return ErrInvalidInput
	}
	quote, err := s.quotes.Latest(ctx, QuoteRequest{PositionID: position.ID, Ticker: position.Ticker, MICCode: position.MICCode, CurrencyCode: position.CurrencyCode})
	if err != nil || !strings.EqualFold(quote.CurrencyCode, position.CurrencyCode) {
		return ErrQuoteUnavailable
	}
	price, err := money.Parse(quote.Price, position.CurrencyCode)
	if err != nil {
		return ErrQuoteUnavailable
	}
	now := s.clock.Now().UTC()
	return s.repository.AddQuote(ctx, Quote{ID: s.ids.New(), UserID: userID, PositionID: position.ID, PriceCents: price.Cents(), ValuedOn: quote.ValuedOn, Source: quote.Source, CreatedAt: now})
}

func (s *Commands) buildPosition(ctx context.Context, userID, positionID uuid.UUID, input PositionInput, createdAt, updatedAt time.Time) (Position, error) {
	t, err := ParseType(input.Type)
	if err != nil || strings.TrimSpace(input.Name) == "" {
		return Position{}, ErrInvalidInput
	}
	openedOn, err := parseDate(input.OpenedOn)
	if err != nil {
		return Position{}, err
	}
	position := Position{ID: positionID, UserID: userID, Type: t, Status: Active, Name: strings.TrimSpace(input.Name), CurrencyCode: strings.ToUpper(strings.TrimSpace(input.CurrencyCode)), OpenedOn: openedOn, PaymentFrequencyMonths: input.PaymentFrequencyMonths, CapitalizesInterest: input.CapitalizesInterest, Ticker: strings.ToUpper(strings.TrimSpace(input.Ticker)), MICCode: strings.ToUpper(strings.TrimSpace(input.MICCode)), FundingAccountID: input.FundingAccountID, CreatedAt: createdAt, UpdatedAt: updatedAt}
	if input.MaturityOn != "" {
		maturity, dateErr := parseDate(input.MaturityOn)
		if dateErr != nil || !maturity.After(openedOn) {
			return Position{}, ErrInvalidInput
		}
		position.MaturityOn = &maturity
	}
	if input.Quantity != "" {
		_, position.Quantity, err = ParseDecimal(input.Quantity)
		if err != nil {
			return Position{}, err
		}
	}
	if input.AnnualRate != "" {
		_, position.AnnualRate, err = ParseDecimal(input.AnnualRate)
		if err != nil {
			return Position{}, err
		}
	}
	if input.Principal != "" {
		value, parseErr := money.Parse(input.Principal, position.CurrencyCode)
		if parseErr != nil {
			return Position{}, ErrInvalidInput
		}
		position.PrincipalCents = value.Cents()
	}
	if input.FaceValue != "" {
		value, parseErr := money.Parse(input.FaceValue, position.CurrencyCode)
		if parseErr != nil {
			return Position{}, ErrInvalidInput
		}
		position.FaceValueCents = value.Cents()
	}
	if input.AcquisitionValue != "" {
		value, parseErr := money.Parse(input.AcquisitionValue, position.CurrencyCode)
		if parseErr != nil {
			return Position{}, ErrInvalidInput
		}
		position.AcquisitionValueCents = value.Cents()
	}
	if position.FundingAccountID != uuid.Nil {
		if position.AcquisitionValueCents == 0 {
			return Position{}, ErrInvalidInput
		}
		account, accountErr := s.accounts.Get(ctx, userID, position.FundingAccountID)
		if accountErr != nil || account.Currency.Code != position.CurrencyCode || account.Archived {
			return Position{}, ErrInvalidInput
		}
	}
	switch t {
	case Deposit:
		if position.PrincipalCents == 0 || position.MaturityOn == nil || position.AnnualRate == "" || position.PaymentFrequencyMonths <= 0 {
			return Position{}, ErrInvalidInput
		}
	case OVDP:
		if position.FaceValueCents == 0 || position.Quantity == "" || position.MaturityOn == nil || position.AnnualRate == "" || position.PaymentFrequencyMonths <= 0 {
			return Position{}, ErrInvalidInput
		}
	case ETF:
		if position.Ticker == "" || position.Quantity == "" || position.MaturityOn != nil {
			return Position{}, ErrInvalidInput
		}
	}
	return position, nil
}

func parseDate(value string) (time.Time, error) {
	date, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, ErrInvalidInput
	}
	return date.UTC(), nil
}

func ptrTime(value time.Time) *time.Time { return &value }

func fundingMovement(id uuid.UUID, position Position) *LedgerMovement {
	return &LedgerMovement{
		ID: id, UserID: position.UserID, PositionID: position.ID,
		AccountID: position.FundingAccountID, Role: "funding",
		AmountCents: position.AcquisitionValueCents, OccurredAt: position.OpenedOn,
		Description: position.Name,
	}
}
