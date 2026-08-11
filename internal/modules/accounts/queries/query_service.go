package queries

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/pagination"
)

type QueryService struct{ repository accounts.ReadRepository }

type (
	AccountView      = accounts.AccountView
	AccountPosition  = accounts.AccountPosition
	CurrencyPosition = accounts.CurrencyPosition
	PositionPoint    = accounts.PositionPoint
	PositionReport   = accounts.PositionReport
)

var ErrNotFound = accounts.ErrNotFound

func NewService(repository accounts.ReadRepository) *QueryService {
	return &QueryService{repository: repository}
}

func (s *QueryService) Get(ctx context.Context, userID, id uuid.UUID) (accounts.AccountView, error) {
	return s.repository.GetView(ctx, userID, id)
}

func (s *QueryService) List(
	ctx context.Context,
	userID uuid.UUID,
	filter accounts.Filter,
	page pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	return s.repository.List(ctx, userID, filter, page)
}

func (s *QueryService) Position(ctx context.Context, userID uuid.UUID) ([]accounts.CurrencyPosition, error) {
	return s.repository.Position(ctx, userID)
}

func (s *QueryService) PositionReport(
	ctx context.Context,
	userID uuid.UUID,
	currencyCode string,
	from, asOf time.Time,
	accountLimit int,
) (accounts.PositionReport, error) {
	return s.repository.PositionReport(ctx, userID, currencyCode, from, asOf, accountLimit)
}
