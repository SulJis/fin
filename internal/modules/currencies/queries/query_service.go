package queries

import (
	"context"
	"strings"

	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/pagination"
)

type (
	Currency     = currencies.Currency
	CurrencyView = currencies.CurrencyView
)

type QueryService struct {
	read  currencies.ReadRepository
	write currencies.WriteRepository
}

func NewService(read currencies.ReadRepository, write currencies.WriteRepository) *QueryService {
	return &QueryService{read: read, write: write}
}

func (s *QueryService) Get(ctx context.Context, code string) (currencies.Currency, error) {
	return s.write.Get(ctx, strings.ToUpper(strings.TrimSpace(code)))
}

func (s *QueryService) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[currencies.CurrencyView], error) {
	return s.read.List(ctx, page)
}
