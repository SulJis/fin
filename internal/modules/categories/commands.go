package categories

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/transaction"
)

type Commands struct {
	repository WriteRepository
	txManager  transaction.Manager
	ids        id.Generator
	clock      clock.Source
}

func NewCommands(
	repository WriteRepository,
	txManager transaction.Manager,
	ids id.Generator,
	clock clock.Source,
) *Commands {
	return &Commands{repository: repository, txManager: txManager, ids: ids, clock: clock}
}

func (s *Commands) Create(
	ctx context.Context,
	userID uuid.UUID,
	name, rawType string,
) (uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return uuid.Nil, ErrInvalidName
	}
	t, err := ParseType(rawType)
	if err != nil {
		return uuid.Nil, err
	}
	now := s.clock.Now().UTC()
	category := Category{
		ID:        s.ids.New(),
		UserID:    userID,
		Name:      name,
		Type:      t,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err = s.repository.Create(ctx, category); err != nil {
		return uuid.Nil, err
	}
	return category.ID, nil
}

func (s *Commands) Update(ctx context.Context, userID, id uuid.UUID, name, rawType string) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		category, err := s.repository.Get(txCtx, userID, id)
		if err != nil {
			return err
		}
		name = strings.TrimSpace(name)
		if name == "" {
			return ErrInvalidName
		}
		t, err := ParseType(rawType)
		if err != nil {
			return err
		}
		category.Name, category.Type, category.UpdatedAt = name, t, now
		return s.repository.Update(txCtx, category)
	})
}

func (s *Commands) Delete(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.repository.Delete(ctx, userID, id, now)
}
