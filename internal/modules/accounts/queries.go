package accounts

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type Queries struct{ repository ReadRepository }

func NewQueries(repository ReadRepository) *Queries {
	return &Queries{repository: repository}
}

func (s *Queries) Get(ctx context.Context, userID, id uuid.UUID) (AccountView, error) {
	return s.repository.GetView(ctx, userID, id)
}

func (s *Queries) List(
	ctx context.Context,
	userID uuid.UUID,
	filter Filter,
	page pagination.Page,
) (pagination.Result[AccountView], error) {
	return s.repository.List(ctx, userID, filter, page)
}

func (s *Queries) Position(ctx context.Context, userID uuid.UUID) ([]CurrencyPosition, error) {
	return s.repository.Position(ctx, userID)
}

func (s *Queries) PositionReport(
	ctx context.Context,
	userID uuid.UUID,
	currencyCode string,
	from, asOf time.Time,
	accountLimit int,
) (PositionReport, error) {
	return s.repository.PositionReport(ctx, userID, currencyCode, from, asOf, accountLimit)
}
