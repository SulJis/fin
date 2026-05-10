package currency

import (
	"context"

	"github.com/suljis/fin/internal/query/readmodel"
)

type ListCurrenciesQuery struct {
	Page     int
	PageSize int
}

type QueryRepo interface {
	List(ctx context.Context, query ListCurrenciesQuery) (readmodel.CurrencyList, error)
	// GetByUUID(ctx context.Context, uuid uuid.UUID) (*readmodel.CurrencyView, error)
	// GetByCode(ctx context.Context, code string) (*readmodel.CurrencyView, error)
}

type QueryHandler struct {
	queryRepo QueryRepo
}

func NewQueryHandler(queryRepo QueryRepo) *QueryHandler {
	return &QueryHandler{queryRepo: queryRepo}
}

func (h *QueryHandler) ListCurrencies(
	ctx context.Context,
	query ListCurrenciesQuery,
) (readmodel.CurrencyList, error) {
	return h.queryRepo.List(ctx, query)
}
