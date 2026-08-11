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
	ID          uuid.UUID
	UserID      uuid.UUID
	AccountID   uuid.UUID
	CategoryID  uuid.UUID
	Type        Type
	AmountCents int64
	OccurredAt  time.Time
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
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
}

type Input struct {
	AccountID, CategoryID uuid.UUID
	Type                  string
	Amount                string
	OccurredAt            time.Time
	Description           string
}
