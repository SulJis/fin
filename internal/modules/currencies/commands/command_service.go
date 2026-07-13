package commands

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/transaction"
)

type Service struct {
	repository currencies.WriteRepository
	txManager  transaction.Manager
	newID      func() uuid.UUID
	now        func() time.Time
}

func NewService(repository currencies.WriteRepository, txManager transaction.Manager) *Service {
	return &Service{repository: repository, txManager: txManager, newID: uuid.New, now: time.Now}
}

func (s *Service) Create(ctx context.Context, code, name, symbol string) (string, error) {
	currency, err := s.currency(s.newID(), code, name, symbol, s.now().UTC())
	if err != nil {
		return "", err
	}
	if err = s.repository.Create(ctx, currency); err != nil {
		return "", err
	}
	return currency.Code, nil
}

func (s *Service) Update(ctx context.Context, currentCode, code, name, symbol string) error {
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.repository.Get(txCtx, NormalizeCode(currentCode))
		if err != nil {
			return err
		}
		updated, err := s.currency(current.ID, code, name, symbol, current.CreatedAt)
		if err != nil {
			return err
		}
		return s.repository.Update(txCtx, current.Code, updated)
	})
}

func (s *Service) Delete(ctx context.Context, code string) error {
	return s.repository.Delete(ctx, NormalizeCode(code), s.now().UTC())
}

func (s *Service) currency(id uuid.UUID, code, name, symbol string, createdAt time.Time) (currencies.Currency, error) {
	code, name = NormalizeCode(code), strings.TrimSpace(name)
	if code == "" {
		return currencies.Currency{}, currencies.ErrInvalidCode
	}
	if name == "" {
		return currencies.Currency{}, currencies.ErrInvalidName
	}
	return currencies.Currency{ID: id, Code: code, Name: name, Symbol: strings.TrimSpace(symbol), CreatedAt: createdAt, UpdatedAt: s.now().UTC()}, nil
}

func NormalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }
