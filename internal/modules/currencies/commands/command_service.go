package commands

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/transaction"
)

type Service struct {
	repository currencies.WriteRepository
	txManager  transaction.Manager
	ids        id.Generator
	clock      clock.Source
}

func NewService(repository currencies.WriteRepository, txManager transaction.Manager, ids id.Generator, clock clock.Source) *Service {
	return &Service{repository: repository, txManager: txManager, ids: ids, clock: clock}
}

func (s *Service) Create(ctx context.Context, code, name, symbol string) (string, error) {
	now := s.clock.Now().UTC()
	currency, err := s.currency(s.ids.New(), code, name, symbol, now, now)
	if err != nil {
		return "", err
	}
	if err = s.repository.Create(ctx, currency); err != nil {
		return "", err
	}
	return currency.Code, nil
}

func (s *Service) Update(ctx context.Context, currentCode, code, name, symbol string) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.repository.Get(txCtx, NormalizeCode(currentCode))
		if err != nil {
			return err
		}
		updated, err := s.currency(current.ID, code, name, symbol, current.CreatedAt, now)
		if err != nil {
			return err
		}
		return s.repository.Update(txCtx, current.Code, updated)
	})
}

func (s *Service) Delete(ctx context.Context, code string) error {
	now := s.clock.Now().UTC()
	return s.repository.Delete(ctx, NormalizeCode(code), now)
}

func (s *Service) currency(id uuid.UUID, code, name, symbol string, createdAt, updatedAt time.Time) (currencies.Currency, error) {
	code, name = NormalizeCode(code), strings.TrimSpace(name)
	if code == "" {
		return currencies.Currency{}, currencies.ErrInvalidCode
	}
	if name == "" {
		return currencies.Currency{}, currencies.ErrInvalidName
	}
	return currencies.Currency{ID: id, Code: code, Name: name, Symbol: strings.TrimSpace(symbol), CreatedAt: createdAt, UpdatedAt: updatedAt}, nil
}

func NormalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }
