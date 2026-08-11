package overview

import (
	"time"

	"github.com/google/uuid"
)

type Currency struct {
	Code, Name, Symbol string
}

type Account struct {
	ID           uuid.UUID
	Name         string
	BalanceCents int64
}

type PositionPoint struct {
	At           time.Time
	BalanceCents int64
}

type Period struct {
	Key, Label  string
	From, To    time.Time
	ChangeCents int64
	Points      []PositionPoint
}

type Transaction struct {
	ID, AccountID              uuid.UUID
	Type                       string
	AmountCents                int64
	OccurredAt                 time.Time
	Description, CategoryName  string
	AccountName                string
	CurrencyCode, CurrencyName string
	CurrencySymbol             string
}

type Projection struct {
	Currencies          []Currency
	Currency            Currency
	CurrentBalanceCents int64
	Accounts            []Account
	Periods             []Period
	RecentTransactions  []Transaction
}
