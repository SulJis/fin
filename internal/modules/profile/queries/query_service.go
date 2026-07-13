package queries

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/profile"
)

type Service struct{ repository profile.Repository }

func NewService(repository profile.Repository) *Service { return &Service{repository: repository} }

func (s *Service) Get(ctx context.Context, userID uuid.UUID) (profile.View, error) {
	return s.repository.Get(ctx, userID)
}
