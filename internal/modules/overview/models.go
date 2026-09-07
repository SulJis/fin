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
	Kind                       string
	Type                       string
	AmountCents                int64
	OccurredAt                 time.Time
	Description, CategoryName  string
	AccountName                string
	CurrencyCode, CurrencyName string
	CurrencySymbol             string
	DestinationAccountID       uuid.UUID
	DestinationAmountCents     int64
	DestinationAccountName     string
	DestinationCurrencyCode    string
	DestinationCurrencySymbol  string
	ExchangeRate               string
	InvestmentPositionID       uuid.UUID
	InvestmentRole             string
}

type Projection struct {
	Currencies              []Currency
	Currency                Currency
	CurrentBalanceCents     int64
	CashBalanceCents        int64
	InvestmentValueCents    int64
	UnpricedInvestmentCount int
	Accounts                []Account
	Periods                 []Period
	RecentTransactions      []Transaction
}
