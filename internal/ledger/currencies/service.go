package currencies

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidCode = errors.New("currency code must not be blank")
	ErrInvalidName = errors.New("currency name must not be blank")
	ErrNotFound    = errors.New("currency not found")
	ErrConflict    = errors.New("currency is already present or referenced")
)

type Currency struct {
	ID        uuid.UUID
	Code      string
	Name      string
	Symbol    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type WriteRepository interface {
	Create(context.Context, Currency) error
	Get(context.Context, string) (Currency, error)
	Update(context.Context, string, Currency) error
	Delete(context.Context, string, time.Time) error
}

type Service struct {
	repository WriteRepository
	newID      func() uuid.UUID
	now        func() time.Time
}

func NewService(repository WriteRepository) *Service {
	return &Service{repository: repository, newID: uuid.New, now: time.Now}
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

func (s *Service) Get(ctx context.Context, code string) (Currency, error) {
	return s.repository.Get(ctx, normalizeCode(code))
}

func (s *Service) Update(ctx context.Context, currentCode, code, name, symbol string) error {
	current, err := s.repository.Get(ctx, normalizeCode(currentCode))
	if err != nil {
		return err
	}
	updated, err := s.currency(current.ID, code, name, symbol, current.CreatedAt)
	if err != nil {
		return err
	}
	return s.repository.Update(ctx, current.Code, updated)
}

func (s *Service) Delete(ctx context.Context, code string) error {
	return s.repository.Delete(ctx, normalizeCode(code), s.now().UTC())
}

func (s *Service) currency(id uuid.UUID, code, name, symbol string, createdAt time.Time) (Currency, error) {
	code, name = normalizeCode(code), strings.TrimSpace(name)
	if code == "" {
		return Currency{}, ErrInvalidCode
	}
	if name == "" {
		return Currency{}, ErrInvalidName
	}
	return Currency{ID: id, Code: code, Name: name, Symbol: strings.TrimSpace(symbol), CreatedAt: createdAt, UpdatedAt: s.now().UTC()}, nil
}

func normalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }
