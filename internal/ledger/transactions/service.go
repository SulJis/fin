package transactions

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/ledger/categories"
	"github.com/suljis/fin/internal/ledger/money"
	"github.com/suljis/fin/internal/pagination"
)

var (
	ErrInvalidInput     = errors.New("invalid transaction")
	ErrNotFound         = errors.New("transaction not found")
	ErrAccountNotFound  = errors.New("account not found")
	ErrCategoryNotFound = errors.New("category not found")
	ErrCategoryType     = errors.New("category type does not match transaction type")
)

type Transaction struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	AccountID   uuid.UUID
	CategoryID  uuid.UUID
	Type        categories.Type
	AmountCents int64
	OccurredAt  time.Time
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type View struct {
	Transaction
	AccountName    string
	CategoryName   string
	CurrencyCode   string
	CurrencyName   string
	CurrencySymbol string
}

type Filter struct {
	AccountID  *uuid.UUID
	CategoryID *uuid.UUID
	Type       categories.Type
	From       *time.Time
	To         *time.Time
}

type Repository interface {
	CurrencyCode(context.Context, uuid.UUID) (string, error)
	Category(context.Context, uuid.UUID, uuid.UUID) (categories.Category, error)
	Create(context.Context, Transaction) error
	Get(context.Context, uuid.UUID, uuid.UUID) (View, error)
	List(context.Context, uuid.UUID, Filter, pagination.Page) (pagination.Result[View], error)
	Update(context.Context, Transaction) error
	Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error
}

type Input struct {
	AccountID, CategoryID uuid.UUID
	Type                  string
	Amount                string
	OccurredAt            time.Time
	Description           string
}

type Service struct {
	repository Repository
	newID      func() uuid.UUID
	now        func() time.Time
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, newID: uuid.New, now: time.Now}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, input Input) (uuid.UUID, error) {
	tx, err := s.build(ctx, userID, s.newID(), input, s.now().UTC(), s.now().UTC())
	if err != nil {
		return uuid.Nil, err
	}
	if err = s.repository.Create(ctx, tx); err != nil {
		return uuid.Nil, err
	}
	return tx.ID, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (View, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, filter Filter, page pagination.Page) (pagination.Result[View], error) {
	return s.repository.List(ctx, userID, filter, page)
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, input Input) error {
	current, err := s.repository.Get(ctx, userID, id)
	if err != nil {
		return err
	}
	tx, err := s.build(ctx, userID, id, input, current.CreatedAt, s.now().UTC())
	if err != nil {
		return err
	}
	return s.repository.Update(ctx, tx)
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.repository.Delete(ctx, userID, id, s.now().UTC())
}

func (s *Service) build(ctx context.Context, userID, id uuid.UUID, input Input, createdAt, updatedAt time.Time) (Transaction, error) {
	if input.AccountID == uuid.Nil || input.CategoryID == uuid.Nil || input.OccurredAt.IsZero() {
		return Transaction{}, ErrInvalidInput
	}
	t, err := categories.ParseType(input.Type)
	if err != nil {
		return Transaction{}, ErrInvalidInput
	}
	currency, err := s.repository.CurrencyCode(ctx, input.AccountID)
	if err != nil {
		return Transaction{}, err
	}
	amount, err := money.Parse(input.Amount, currency)
	if err != nil {
		return Transaction{}, err
	}
	category, err := s.repository.Category(ctx, userID, input.CategoryID)
	if err != nil {
		return Transaction{}, err
	}
	if category.Type != t {
		return Transaction{}, ErrCategoryType
	}
	return Transaction{
		ID: id, UserID: userID, AccountID: input.AccountID, CategoryID: input.CategoryID,
		Type: t, AmountCents: amount.Cents(), OccurredAt: input.OccurredAt.UTC(),
		Description: strings.TrimSpace(input.Description), CreatedAt: createdAt, UpdatedAt: updatedAt,
	}, nil
}
