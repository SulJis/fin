package accounts

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/currency"
	"github.com/suljis/fin/internal/pagination"
)

type WriteRepository interface {
	Add(context.Context, Account) (Account, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (Account, error)
	Save(context.Context, Account) (Account, error)
	Remove(context.Context, Account) error
}

type CurrencyView = currency.View

type AccountView struct {
	UUID                uuid.UUID
	UserID              uuid.UUID
	Name                string
	Type                Type
	Currency            CurrencyView
	Archived            bool
	OpeningBalanceCents int64
	OpeningBalanceAt    time.Time
	IncludeInPosition   bool
	CurrentBalanceCents int64
	LastActivityAt      *time.Time
	TransactionCount    int
}

type Filter struct{ Search string }

type CurrencyPosition struct {
	Code, Name, Symbol string
	BalanceCents       int64
	AccountCount       int
}

type PositionPoint struct {
	At           time.Time
	BalanceCents int64
}

type AccountPosition struct {
	UUID         uuid.UUID
	Name         string
	BalanceCents int64
}

type PositionReport struct {
	Accounts []AccountPosition
	History  []PositionPoint
}

type ReadRepository interface {
	GetView(context.Context, uuid.UUID, uuid.UUID) (AccountView, error)
	List(
		context.Context,
		uuid.UUID,
		Filter,
		pagination.Page,
	) (pagination.Result[AccountView], error)
	Position(context.Context, uuid.UUID) ([]CurrencyPosition, error)
	PositionReport(
		context.Context,
		uuid.UUID,
		string,
		time.Time,
		time.Time,
		int,
	) (PositionReport, error)
}
