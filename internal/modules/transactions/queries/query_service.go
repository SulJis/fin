package queries

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/pagination"
)

type Service struct{ repository transactions.Repository }

type (
	View   = transactions.View
	Filter = transactions.Filter
)

func NewService(repository transactions.Repository) *Service { return &Service{repository: repository} }

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (transactions.View, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) List(
	ctx context.Context,
	userID uuid.UUID,
	filter transactions.Filter,
	page pagination.Page,
) (pagination.Result[transactions.View], error) {
	return s.repository.List(ctx, userID, filter, page)
}

func (s *Service) ListAccountActivity(
	ctx context.Context,
	userID, accountID uuid.UUID,
	page pagination.Page,
) (pagination.Result[transactions.View], error) {
	return s.repository.ListAccountActivity(ctx, userID, accountID, page)
}
