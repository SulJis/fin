package investments

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput     = errors.New("invalid investment position")
	ErrNotFound         = errors.New("investment position not found")
	ErrPaymentNotFound  = errors.New("investment payment not found")
	ErrAlreadyReceived  = errors.New("investment payment was already received")
	ErrQuoteUnavailable = errors.New("market quote is unavailable")
)

type Type string

const (
	OVDP    Type = "ovdp"
	Deposit Type = "deposit"
	ETF     Type = "etf"
)

type Status string

const (
	Active Status = "active"
	Closed Status = "closed"
)

type PaymentKind string

const (
	Interest       PaymentKind = "interest"
	Coupon         PaymentKind = "coupon"
	Capitalization PaymentKind = "capitalization"
	Redemption     PaymentKind = "redemption"
)

type Position struct {
	ID, UserID                 uuid.UUID
	Type                       Type
	Status                     Status
	Name, CurrencyCode, Symbol string
	OpenedOn                   time.Time
	MaturityOn                 *time.Time
	PrincipalCents             int64
	FaceValueCents             int64
	Quantity                   string
	AnnualRate                 string
	PaymentFrequencyMonths     int
	CapitalizesInterest        bool
	Ticker, MICCode            string
	AcquisitionValueCents      int64
	FundingAccountID           uuid.UUID
	ArchivedAt                 *time.Time
	CreatedAt, UpdatedAt       time.Time
}

type Payment struct {
	ID, UserID, PositionID uuid.UUID
	PositionName           string
	Kind                   PaymentKind
	DueOn                  time.Time
	ExpectedCents          int64
	Source                 string
	Edited                 bool
	ReceivedAt             *time.Time
	ReceivedCents          int64
	ReceivingAccountID     uuid.UUID
	LedgerTransactionID    uuid.UUID
	CreatedAt, UpdatedAt   time.Time
}

type Quote struct {
	ID, UserID, PositionID uuid.UUID
	PriceCents             int64
	ValuedOn               time.Time
	Source                 string
	Manual                 bool
	CreatedAt              time.Time
}

type PositionInput struct {
	Type, Name, CurrencyCode, OpenedOn, MaturityOn string
	Principal, FaceValue, Quantity, AnnualRate     string
	PaymentFrequencyMonths                         int
	CapitalizesInterest                            bool
	Ticker, MICCode, AcquisitionValue              string
	FundingAccountID                               uuid.UUID
}

type PaymentInput struct {
	Kind, DueOn, ExpectedAmount string
}

type EditPaymentInput = PaymentInput

type ReceivePaymentInput struct {
	ReceivedAt time.Time
	Amount     string
	AccountID  uuid.UUID
}

type ManualQuoteInput struct {
	Price, ValuedOn string
}

type QuoteRequest struct {
	PositionID                    uuid.UUID
	Ticker, MICCode, CurrencyCode string
}

type MarketQuote struct {
	Price        string
	CurrencyCode string
	ValuedOn     time.Time
	Source       string
}

func ParseType(value string) (Type, error) {
	t := Type(strings.ToLower(strings.TrimSpace(value)))
	if t != OVDP && t != Deposit && t != ETF {
		return "", ErrInvalidInput
	}
	return t, nil
}

func (t Type) Label() string {
	switch t {
	case OVDP:
		return "OVDP"
	case Deposit:
		return "Deposit"
	default:
		return "ETF"
	}
}
