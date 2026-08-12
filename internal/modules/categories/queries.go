package categories

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type Queries struct{ repository ReadRepository }

func NewQueries(repository ReadRepository) *Queries { return &Queries{repository: repository} }

func (s *Queries) Get(ctx context.Context, userID, id uuid.UUID) (Category, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Queries) List(
	ctx context.Context,
	userID uuid.UUID,
	page pagination.Page,
) (pagination.Result[Category], error) {
	return s.repository.List(ctx, userID, page)
}
