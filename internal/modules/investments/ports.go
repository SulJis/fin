package investments

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type WriteRepository interface {
	Create(context.Context, Position, []Payment, *LedgerMovement) error
	GetForUpdate(context.Context, uuid.UUID, uuid.UUID) (Position, error)
	Update(context.Context, Position) error
	ReplaceFundingMovement(context.Context, uuid.UUID, uuid.UUID, time.Time, *LedgerMovement) error
	Archive(context.Context, uuid.UUID, uuid.UUID, time.Time) error
	ReplaceFutureGeneratedPayments(context.Context, uuid.UUID, uuid.UUID, time.Time, []Payment) error
	AddPayment(context.Context, Payment) error
	GetPaymentForUpdate(context.Context, uuid.UUID, uuid.UUID) (Payment, error)
	UpdatePayment(context.Context, Payment, *LedgerMovement) error
	UpdatePaymentTerms(context.Context, Payment) error
	ReversePayment(context.Context, Payment, time.Time) error
	AddQuote(context.Context, Quote) error
}

type ReadRepository interface {
	List(context.Context, uuid.UUID, time.Time, pagination.Page) (pagination.Result[PositionView], error)
	GetView(context.Context, uuid.UUID, uuid.UUID) (PositionView, error)
	Upcoming(context.Context, uuid.UUID, time.Time, int) ([]PaymentView, error)
	Currencies(context.Context, uuid.UUID, time.Time) ([]CurrencySummary, error)
}

type QuoteProvider interface {
	Latest(context.Context, QuoteRequest) (MarketQuote, error)
}

type LedgerMovement struct {
	ID, UserID, PositionID, PaymentID, AccountID uuid.UUID
	Role                                         string
	AmountCents                                  int64
	OccurredAt                                   time.Time
	Description                                  string
}

type PositionView struct {
	Position
	CurrentValueCents int64
	AccruedCents      int64
	CapitalizedCents  int64
	AccrualFrom       *time.Time
	Quote             *Quote
	NextPayment       *Payment
	Unpriced          bool
	Stale             bool
	Payments          []Payment
}

type PaymentView struct {
	Payment
	CurrencyCode, CurrencySymbol string
	Overdue                      bool
}

type CurrencySummary struct {
	Code, Name, Symbol           string
	ValueCents                   int64
	PositionCount, UnpricedCount int
}
