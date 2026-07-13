package queries

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/pagination"
)

type Category = categories.Category

var ErrNotFound = categories.ErrNotFound

type Service struct{ repository categories.Repository }

func NewService(repository categories.Repository) *Service { return &Service{repository: repository} }

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (categories.Category, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) List(
	ctx context.Context,
	userID uuid.UUID,
	page pagination.Page,
) (pagination.Result[categories.Category], error) {
	return s.repository.List(ctx, userID, page)
}
