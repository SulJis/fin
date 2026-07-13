package queries

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/pagination"
)

type AccountView = accounts.AccountView

var ErrNotFound = accounts.ErrNotFound

type QueryService struct{ repository accounts.ReadRepository }

func NewService(repository accounts.ReadRepository) *QueryService {
	return &QueryService{repository: repository}
}

func (s *QueryService) Get(ctx context.Context, id uuid.UUID) (accounts.AccountView, error) {
	return s.repository.GetView(ctx, id)
}

func (s *QueryService) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	return s.repository.List(ctx, page)
}
