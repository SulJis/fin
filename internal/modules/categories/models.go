package categories

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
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
