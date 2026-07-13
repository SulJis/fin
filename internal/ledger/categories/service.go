package categories

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

var (
	ErrInvalidName = errors.New("category name must not be blank")
	ErrInvalidType = errors.New("category type must be income or expense")
	ErrNotFound    = errors.New("category not found")
	ErrConflict    = errors.New("category is already present or referenced")
)

type Type string

const (
	Income  Type = "income"
	Expense Type = "expense"
)

func ParseType(value string) (Type, error) {
	t := Type(strings.ToLower(strings.TrimSpace(value)))
	if t != Income && t != Expense {
		return "", ErrInvalidType
	}
	return t, nil
}

type Category struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	Type      Type
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Repository interface {
	Create(context.Context, Category) error
	Get(context.Context, uuid.UUID, uuid.UUID) (Category, error)
	List(context.Context, uuid.UUID, pagination.Page) (pagination.Result[Category], error)
	Update(context.Context, Category) error
	Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error
}

type Service struct {
	repository Repository
	newID      func() uuid.UUID
	now        func() time.Time
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, newID: uuid.New, now: time.Now}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, name, rawType string) (uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return uuid.Nil, ErrInvalidName
	}
	t, err := ParseType(rawType)
	if err != nil {
		return uuid.Nil, err
	}
	now := s.now().UTC()
	category := Category{ID: s.newID(), UserID: userID, Name: name, Type: t, CreatedAt: now, UpdatedAt: now}
	if err = s.repository.Create(ctx, category); err != nil {
		return uuid.Nil, err
	}
	return category.ID, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Category, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, page pagination.Page) (pagination.Result[Category], error) {
	return s.repository.List(ctx, userID, page)
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, name, rawType string) error {
	category, err := s.repository.Get(ctx, userID, id)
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
	category.Name, category.Type, category.UpdatedAt = name, t, s.now().UTC()
	return s.repository.Update(ctx, category)
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.repository.Delete(ctx, userID, id, s.now().UTC())
}
