package currencies

import (
	"context"

	"github.com/suljis/fin/internal/pagination"
)

type CurrencyView struct {
	Name   string
	Symbol string
	Code   string
}

type ReadRepository interface {
	List(context.Context, pagination.Page) (pagination.Result[CurrencyView], error)
}

type QueryService struct{ repository ReadRepository }

func NewQueryService(repository ReadRepository) *QueryService {
	return &QueryService{repository: repository}
}

func (s *QueryService) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[CurrencyView], error) {
	return s.repository.List(ctx, page)
}
