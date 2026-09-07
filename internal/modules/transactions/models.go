package transactions

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput         = errors.New("invalid transaction")
	ErrInvalidType          = errors.New("transaction type must be income or expense")
	ErrNotFound             = errors.New("transaction not found")
	ErrAccountNotFound      = errors.New("account not found")
	ErrCategoryNotFound     = errors.New("category not found")
	ErrCategoryType         = errors.New("category type does not match transaction type")
	ErrBeforeAccountOpening = errors.New("transaction predates account opening balance")
	ErrAccountArchived      = errors.New("account is archived")
	ErrTransferNotFound     = errors.New("transfer not found")
	ErrSameAccount          = errors.New("source and destination accounts must differ")
	ErrTransferValues       = errors.New("enter any two of source amount, destination amount, and exchange rate")
	ErrExchangeRateRequired = errors.New("exchange rate is required for different currencies")
	ErrUnexpectedRate       = errors.New("exchange rate is not allowed for the same currency")
	ErrDestinationAmount    = errors.New("destination amount does not match the exchange rate")
	ErrInvalidCommission    = errors.New("invalid transfer commission")
)

type Type string

const (
	Income  Type = "income"
	Expense Type = "expense"
)

func ParseType(value string) (Type, error) {
	t := Type(strings.ToLower(strings.TrimSpace(value)))
	if t != Income && t != Expense {
		return "", ErrInvalidType
	}
	return t, nil
}

type Transaction struct {
	ID                   uuid.UUID
	UserID               uuid.UUID
	AccountID            uuid.UUID
	CategoryID           uuid.UUID
	Type                 Type
	AmountCents          int64
	OccurredAt           time.Time
	Description          string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	TransferID           uuid.UUID
	TransferRole         TransferRole
	InvestmentPositionID uuid.UUID
	InvestmentRole       string
}

type TransferRole string

const (
	TransferSource      TransferRole = "source"
	TransferDestination TransferRole = "destination"
	TransferCommission  TransferRole = "commission"
)

type CommissionSide string

const (
	CommissionSource      CommissionSide = "source"
	CommissionDestination CommissionSide = "destination"
)

type TransferInput struct {
	SourceAccountID      uuid.UUID
	DestinationAccountID uuid.UUID
	SourceAmount         string
	DestinationAmount    string
	ExchangeRate         string
	CommissionSide       string
	CommissionAmount     string
	CommissionCategoryID uuid.UUID
	OccurredAt           time.Time
	Description          string
}

type Transfer struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	Source         Transaction
	Destination    Transaction
	Commission     *Transaction
	ExchangeRate   string
	CommissionSide CommissionSide
	OccurredAt     time.Time
	Description    string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type TransferView struct {
	Transfer
	SourceAccountName, SourceCurrencyCode, SourceCurrencySymbol                string
	DestinationAccountName, DestinationCurrencyCode, DestinationCurrencySymbol string
	CommissionCategoryName                                                     string
	SourceBalanceAfterCents, DestinationBalanceAfterCents                      int64
}

type ActivityKind string

const (
	ActivityTransaction ActivityKind = "transaction"
	ActivityTransfer    ActivityKind = "transfer"
	ActivityInvestment  ActivityKind = "investment"
)

type LedgerEvent struct {
	Kind        ActivityKind
	OccurredAt  time.Time
	Transaction *View
	Transfer    *TransferView
}

type RateSuggestion struct {
	Rate       string
	OccurredAt time.Time
}

type View struct {
	Transaction
	AccountName       string
	CategoryName      string
	CurrencyCode      string
	CurrencyName      string
	CurrencySymbol    string
	BalanceAfterCents int64
}

type Filter struct {
	AccountID  *uuid.UUID
	CategoryID *uuid.UUID
	Type       Type
	From       *time.Time
	To         *time.Time
	Kind       string
}

type Input struct {
	AccountID, CategoryID uuid.UUID
	Type                  string
	Amount                string
	OccurredAt            time.Time
	Description           string
}
