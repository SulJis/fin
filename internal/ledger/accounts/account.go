package accounts

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidName      = errors.New("account name must not be blank")
	ErrInvalidCurrency  = errors.New("currency code must not be blank")
	ErrCurrencyNotFound = errors.New("currency not found")
	ErrNotFound         = errors.New("account not found")
	ErrConflict         = errors.New("account was modified concurrently")
)

type Account struct {
	id           uuid.UUID
	name         string
	currencyCode string
	createdAt    time.Time
	updatedAt    time.Time
	archivedAt   *time.Time
	version      int64
}

func New(id uuid.UUID, name, currencyCode string, now time.Time) (Account, error) {
	name, err := normalizeName(name)
	if err != nil {
		return Account{}, err
	}
	currencyCode = strings.ToUpper(strings.TrimSpace(currencyCode))
	if currencyCode == "" {
		return Account{}, ErrInvalidCurrency
	}
	return Account{
		id:           id,
		name:         name,
		currencyCode: currencyCode,
		createdAt:    now,
		updatedAt:    now,
		version:      1,
	}, nil
}

func Restore(
	id uuid.UUID,
	name string,
	currencyCode string,
	createdAt, updatedAt time.Time,
	archivedAt *time.Time,
	version int64,
) Account {
	return Account{
		id: id, name: name, currencyCode: currencyCode,
		createdAt: createdAt, updatedAt: updatedAt, archivedAt: archivedAt, version: version,
	}
}

func (a *Account) Rename(name string, now time.Time) error {
	name, err := normalizeName(name)
	if err != nil {
		return err
	}
	a.name = name
	a.updatedAt = now
	return nil
}

func (a *Account) Archive(now time.Time) {
	a.archivedAt = &now
	a.updatedAt = now
}

func (a *Account) Unarchive(now time.Time) {
	a.archivedAt = nil
	a.updatedAt = now
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrInvalidName
	}
	return name, nil
}

func (a Account) ID() uuid.UUID {
	return a.id
}

func (a Account) Name() string {
	return a.name
}

func (a Account) CurrencyCode() string {
	return a.currencyCode
}

func (a Account) CreatedAt() time.Time {
	return a.createdAt
}

func (a Account) UpdatedAt() time.Time {
	return a.updatedAt
}

func (a Account) ArchivedAt() *time.Time {
	return a.archivedAt
}

func (a Account) Version() int64 {
	return a.version
}
