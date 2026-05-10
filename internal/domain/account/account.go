package account

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/domain/validation"
)

type Account struct {
	uuid         uuid.UUID
	name         string
	currencyUUID uuid.UUID
	createdAt    time.Time
	updatedAt    time.Time
	archivedAt   time.Time
	deletedAt    time.Time
}

func NewAccount(name string, currencyUUID uuid.UUID) (*Account, error) {
	accountUUID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt
	archivedAt := time.Time{}
	deletedAt := time.Time{}

	return buildAccount(
		accountUUID,
		name,
		currencyUUID,
		createdAt,
		updatedAt,
		archivedAt,
		deletedAt,
	)
}

func NewAccountFromStorage(
	uuid uuid.UUID,
	name string,
	currencyUUID uuid.UUID,
	createdAt, updatedAt, archivedAt, deletedAt time.Time,
) (*Account, error) {
	return buildAccount(uuid, name, currencyUUID, createdAt, updatedAt, archivedAt, deletedAt)
}

func buildAccount(
	uuid uuid.UUID,
	name string,
	currencyUUID uuid.UUID,
	createdAt, updatedAt, archivedAt, deletedAt time.Time,
) (*Account, error) {
	err := validateName(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAccount, err)
	}
	err = validation.ValidateUUIDNotEmpty(uuid)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAccount, err)
	}
	err = validateCurrencyUUID(currencyUUID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAccount, err)
	}
	return &Account{
		uuid:         uuid,
		name:         name,
		currencyUUID: currencyUUID,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
		archivedAt:   archivedAt,
		deletedAt:    deletedAt,
	}, nil
}

func (a *Account) UUID() uuid.UUID {
	return a.uuid
}

func (a *Account) Name() string {
	return a.name
}

func (a *Account) SetName(name string) error {
	err := validateName(name)
	if err != nil {
		return err
	}
	a.name = name
	a.updatedAt = time.Now()
	return nil
}

func (a *Account) CurrencyUUID() uuid.UUID {
	return a.currencyUUID
}

func (a *Account) CreatedAt() time.Time {
	return a.createdAt
}

func (a *Account) UpdatedAt() time.Time {
	return a.updatedAt
}

func (a *Account) ArchivedAt() time.Time {
	return a.archivedAt
}

func (a *Account) DeletedAt() time.Time {
	return a.deletedAt
}

func (a *Account) IsArchived() bool {
	return !a.archivedAt.IsZero()
}

func (a *Account) IsDeleted() bool {
	return !a.deletedAt.IsZero()
}

func (a *Account) Archive() {
	a.archivedAt = time.Now()
	a.updatedAt = a.archivedAt
}

func (a *Account) Unarchive() {
	a.archivedAt = time.Time{}
	a.updatedAt = time.Now()
}

func (a *Account) Delete() {
	a.deletedAt = time.Now()
	a.updatedAt = a.deletedAt
}

func validateName(name string) error {
	err := validation.ValidateStringNotEmpty(name)
	if err != nil {
		return fmt.Errorf("invalid name: %w", err)
	}
	return nil
}

func validateCurrencyUUID(currencyUUID uuid.UUID) error {
	err := validation.ValidateUUIDNotEmpty(currencyUUID)
	if err != nil {
		return fmt.Errorf("invalid currencyUUID: %w", err)
	}

	return nil
}
