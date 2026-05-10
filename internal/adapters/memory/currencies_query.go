package memory

import (
	"context"
	"fmt"

	currencyQuery "github.com/suljis/fin/internal/query/currency"
	"github.com/suljis/fin/internal/query/readmodel"
)

type CurrenciesQueryRepo struct {
	store *Store
}

func NewCurrenciesQueryRepo(store *Store) *CurrenciesQueryRepo {
	return &CurrenciesQueryRepo{store: store}
}

func (r *CurrenciesQueryRepo) List(
	ctx context.Context,
	query currencyQuery.ListCurrenciesQuery,
) (readmodel.CurrencyList, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	if query.Page < 0 || query.PageSize <= 0 {
		return readmodel.CurrencyList{}, fmt.Errorf(
			"invalid pagination: page=%d pageSize=%d",
			query.Page,
			query.PageSize,
		)
	}

	currencies := make([]readmodel.CurrencyView, 0, len(r.store.currencies))
	for _, c := range r.store.currencies {
		currencies = append(currencies, readmodel.CurrencyView{
			Name:   c.Name,
			Symbol: c.Symbol,
			Code:   c.Code,
		})
	}

	total := len(currencies)
	start := min((query.Page-1)*query.PageSize, total)
	end := min(start+query.PageSize, total)

	currenciesSlice := currencies[start:end]

	return readmodel.CurrencyList{
		Currencies: currenciesSlice,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
	}, nil
}
