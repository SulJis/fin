package accounts

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type QueryService struct{ repository ReadRepository }

func NewQueryService(repository ReadRepository) *QueryService {
	return &QueryService{repository: repository}
}

func (s *QueryService) Get(ctx context.Context, id uuid.UUID) (AccountView, error) {
	return s.repository.GetView(ctx, id)
}

func (s *QueryService) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[AccountView], error) {
	return s.repository.List(ctx, page)
}
