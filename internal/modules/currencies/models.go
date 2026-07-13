package currencies

import (
	"errors"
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

type CurrencyView struct {
	Name   string
	Symbol string
	Code   string
}
