package profile

import (
	"context"

	"github.com/google/uuid"
)

type Queries struct{ repository ReadRepository }

func NewQueries(repository ReadRepository) *Queries { return &Queries{repository: repository} }

func (s *Queries) Get(ctx context.Context, userID uuid.UUID) (View, error) {
	return s.repository.Get(ctx, userID)
}
