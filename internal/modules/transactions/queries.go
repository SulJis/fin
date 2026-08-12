package transactions

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type Queries struct{ repository ReadRepository }

func NewQueries(repository ReadRepository) *Queries { return &Queries{repository: repository} }

func (s *Queries) Get(ctx context.Context, userID, id uuid.UUID) (View, error) {
	return s.repository.GetView(ctx, userID, id)
}

func (s *Queries) List(
	ctx context.Context,
	userID uuid.UUID,
	filter Filter,
	page pagination.Page,
) (pagination.Result[View], error) {
	return s.repository.List(ctx, userID, filter, page)
}

func (s *Queries) ListAccountActivity(
	ctx context.Context,
	userID, accountID uuid.UUID,
	page pagination.Page,
) (pagination.Result[View], error) {
	return s.repository.ListAccountActivity(ctx, userID, accountID, page)
}
