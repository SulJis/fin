package commands

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/transaction"
)

type Service struct {
	repository categories.Repository
	txManager  transaction.Manager
	ids        id.Generator
	clock      clock.Source
}

func NewService(repository categories.Repository, txManager transaction.Manager, ids id.Generator, clock clock.Source) *Service {
	return &Service{repository: repository, txManager: txManager, ids: ids, clock: clock}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, name, rawType string) (uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return uuid.Nil, categories.ErrInvalidName
	}
	t, err := categories.ParseType(rawType)
	if err != nil {
		return uuid.Nil, err
	}
	now := s.clock.Now().UTC()
	category := categories.Category{ID: s.ids.New(), UserID: userID, Name: name, Type: t, CreatedAt: now, UpdatedAt: now}
	if err = s.repository.Create(ctx, category); err != nil {
		return uuid.Nil, err
	}
	return category.ID, nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, name, rawType string) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		category, err := s.repository.Get(txCtx, userID, id)
		if err != nil {
			return err
		}
		name = strings.TrimSpace(name)
		if name == "" {
			return categories.ErrInvalidName
		}
		t, err := categories.ParseType(rawType)
		if err != nil {
			return err
		}
		category.Name, category.Type, category.UpdatedAt = name, t, now
		return s.repository.Update(txCtx, category)
	})
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.repository.Delete(ctx, userID, id, now)
}
