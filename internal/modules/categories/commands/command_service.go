package commands

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/transaction"
)

type Service struct {
	repository categories.Repository
	txManager  transaction.Manager
	newID      func() uuid.UUID
	now        func() time.Time
}

func NewService(repository categories.Repository, txManager transaction.Manager) *Service {
	return &Service{repository: repository, txManager: txManager, newID: uuid.New, now: time.Now}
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
	now := s.now().UTC()
	category := categories.Category{ID: s.newID(), UserID: userID, Name: name, Type: t, CreatedAt: now, UpdatedAt: now}
	if err = s.repository.Create(ctx, category); err != nil {
		return uuid.Nil, err
	}
	return category.ID, nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, name, rawType string) error {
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
		category.Name, category.Type, category.UpdatedAt = name, t, s.now().UTC()
		return s.repository.Update(txCtx, category)
	})
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.repository.Delete(ctx, userID, id, s.now().UTC())
}
