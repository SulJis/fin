package currencies

import (
	"context"
	"strings"

	"github.com/suljis/fin/internal/pagination"
)

type Queries struct {
	read  ReadRepository
	write WriteRepository
}

func NewQueries(read ReadRepository, write WriteRepository) *Queries {
	return &Queries{read: read, write: write}
}

func (s *Queries) Get(ctx context.Context, code string) (Currency, error) {
	return s.write.Get(ctx, strings.ToUpper(strings.TrimSpace(code)))
}

func (s *Queries) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[CurrencyView], error) {
	return s.read.List(ctx, page)
}
