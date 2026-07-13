package currencies

import (
	"context"
	"time"

	"github.com/suljis/fin/internal/pagination"
)

type WriteRepository interface {
	Create(context.Context, Currency) error
	Get(context.Context, string) (Currency, error)
	Update(context.Context, string, Currency) error
	Delete(context.Context, string, time.Time) error
}

type ReadRepository interface {
	List(context.Context, pagination.Page) (pagination.Result[CurrencyView], error)
}
