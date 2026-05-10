package currency

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/domain/validation"
)

type Currency struct {
	UUID      uuid.UUID
	Name      string
	Symbol    string
	Code      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}

func NewCurrency(name, symbol, code string) (*Currency, error) {
	currencyUUID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt
	deletedAt := time.Time{}

	return buildCurrency(currencyUUID, name, symbol, code, createdAt, updatedAt, deletedAt)
}

func NewCurrencyFromStorage(
	uuid uuid.UUID,
	name, symbol, code string,
	createdAt, updatedAt, deletedAt time.Time,
) (*Currency, error) {
	return buildCurrency(uuid, name, symbol, code, createdAt, updatedAt, deletedAt)
}

func buildCurrency(
	uuid uuid.UUID,
	name, symbol, code string,
	createdAt, updatedAt, deletedAt time.Time,
) (*Currency, error) {
	err := validateName(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCurrency, err)
	}
	err = validateSymbol(symbol)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCurrency, err)
	}
	err = validateCode(code)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCurrency, err)
	}
	err = validation.ValidateUUIDNotEmpty(uuid)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCurrency, err)
	}
	return &Currency{
		UUID:      uuid,
		Name:      name,
		Symbol:    symbol,
		Code:      code,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
		DeletedAt: deletedAt,
	}, nil
}

func validateName(name string) error {
	err := validation.ValidateStringNotEmpty(name)
	if err != nil {
		return fmt.Errorf("invalid name: %w", err)
	}
	return nil
}

func validateSymbol(symbol string) error {
	err := validation.ValidateStringNotEmpty(symbol)
	if err != nil {
		return fmt.Errorf("invalid symbol: %w", err)
	}
	return nil
}

func validateCode(code string) error {
	err := validation.ValidateStringNotEmpty(code)
	if err != nil {
		return fmt.Errorf("invalid code: %w", err)
	}
	return nil
}
