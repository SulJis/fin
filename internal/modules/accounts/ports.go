package accounts

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/currency"
	"github.com/suljis/fin/internal/pagination"
)

type Repository interface {
	Add(context.Context, Account) (Account, error)
	Get(context.Context, uuid.UUID) (Account, error)
	Save(context.Context, Account) (Account, error)
	Remove(context.Context, Account) error
}

type CurrencyView = currency.View

type AccountView struct {
	UUID     uuid.UUID
	Name     string
	Currency CurrencyView
	Archived bool
}

type ReadRepository interface {
	GetView(context.Context, uuid.UUID) (AccountView, error)
	List(context.Context, pagination.Page) (pagination.Result[AccountView], error)
}
