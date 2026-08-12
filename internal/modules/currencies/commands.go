package currencies

import (
	"context"
	"strings"
	"time"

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

func (s *Commands) Create(ctx context.Context, code, name, symbol string) (string, error) {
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

func (s *Commands) Update(ctx context.Context, currentCode, code, name, symbol string) error {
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

func (s *Commands) Delete(ctx context.Context, code string) error {
	now := s.clock.Now().UTC()
	return s.repository.Delete(ctx, NormalizeCode(code), now)
}

func (s *Commands) currency(
	id uuid.UUID,
	code, name, symbol string,
	createdAt, updatedAt time.Time,
) (Currency, error) {
	code, name = NormalizeCode(code), strings.TrimSpace(name)
	if code == "" {
		return Currency{}, ErrInvalidCode
	}
	if name == "" {
		return Currency{}, ErrInvalidName
	}
	return Currency{
		ID:        id,
		Code:      code,
		Name:      name,
		Symbol:    strings.TrimSpace(symbol),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func NormalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }
