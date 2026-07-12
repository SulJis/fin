package postgres

import (
	"context"
	"fmt"

	"github.com/suljis/fin/internal/ledger/currencies"
	"github.com/suljis/fin/internal/pagination"
)

type Repository struct {
	queries *Queries
}

func NewRepository(db DBTX) *Repository {
	return &Repository{queries: New(db)}
}

func (r *Repository) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[currencies.CurrencyView], error) {
	rows, err := r.queries.ListCurrencyViews(ctx, ListCurrencyViewsParams{
		PageOffset: int32(page.Offset()),
		PageSize:   int32(page.Size),
	})
	if err != nil {
		return pagination.Result[currencies.CurrencyView]{}, fmt.Errorf("list currencies: %w", err)
	}
	items := make([]currencies.CurrencyView, len(rows))
	total := 0
	for i, row := range rows {
		items[i] = currencies.CurrencyView{Name: row.Name, Symbol: row.Symbol, Code: row.Code}
		total = int(row.Total)
	}
	return pagination.Result[currencies.CurrencyView]{Items: items, Total: total, Page: page}, nil
}
