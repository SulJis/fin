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
	ErrInvalidType      = errors.New("invalid account type")
	ErrInvalidOpening   = errors.New("invalid account opening balance")
	ErrCurrencyNotFound = errors.New("currency not found")
	ErrNotFound         = errors.New("account not found")
	ErrConflict         = errors.New("account was modified concurrently")
)

type Type string

const (
	Checking   Type = "checking"
	Savings    Type = "savings"
	Cash       Type = "cash"
	CreditCard Type = "credit_card"
	Investment Type = "investment"
	Other      Type = "other"
)

func ParseType(value string) (Type, error) {
	t := Type(strings.ToLower(strings.TrimSpace(value)))
	switch t {
	case Checking, Savings, Cash, CreditCard, Investment, Other:
		return t, nil
	default:
		return "", ErrInvalidType
	}
}

func (t Type) Label() string {
	switch t {
	case Checking:
		return "Checking"
	case Savings:
		return "Savings"
	case Cash:
		return "Cash"
	case CreditCard:
		return "Credit card"
	case Investment:
		return "Investment"
	default:
		return "Other"
	}
}

type CreateInput struct {
	Name                string
	CurrencyCode        string
	Type                string
	OpeningBalanceCents int64
	OpeningBalanceAt    time.Time
	IncludeInPosition   bool
}

type UpdateInput struct {
	Name                string
	Type                string
	OpeningBalanceCents int64
	IncludeInPosition   bool
}

type Account struct {
	id                  uuid.UUID
	userID              uuid.UUID
	name                string
	currencyCode        string
	accountType         Type
	openingBalanceCents int64
	openingBalanceAt    time.Time
	includeInPosition   bool
	createdAt           time.Time
	updatedAt           time.Time
	archivedAt          *time.Time
	version             int64
}

func New(id uuid.UUID, name, currencyCode string, now time.Time) (Account, error) {
	return NewOwned(id, uuid.Nil, CreateInput{
		Name: name, CurrencyCode: currencyCode, Type: string(Other), OpeningBalanceAt: now,
		IncludeInPosition: true,
	}, now)
}

func NewOwned(id, userID uuid.UUID, input CreateInput, now time.Time) (Account, error) {
	name, err := normalizeName(input.Name)
	if err != nil {
		return Account{}, err
	}
	currencyCode := strings.ToUpper(strings.TrimSpace(input.CurrencyCode))
	if currencyCode == "" {
		return Account{}, ErrInvalidCurrency
	}
	accountType, err := ParseType(input.Type)
	if err != nil {
		return Account{}, err
	}
	if input.OpeningBalanceAt.IsZero() {
		return Account{}, ErrInvalidOpening
	}
	return Account{
		id:                  id,
		userID:              userID,
		name:                name,
		currencyCode:        currencyCode,
		accountType:         accountType,
		openingBalanceCents: input.OpeningBalanceCents,
		openingBalanceAt:    input.OpeningBalanceAt.UTC(),
		includeInPosition:   input.IncludeInPosition,
		createdAt:           now,
		updatedAt:           now,
		version:             1,
	}, nil
}

func Restore(
	id, userID uuid.UUID,
	name string,
	currencyCode string, accountType Type, openingBalanceCents int64, openingBalanceAt time.Time,
	includeInPosition bool,
	createdAt, updatedAt time.Time,
	archivedAt *time.Time,
	version int64,
) Account {
	return Account{
		id:                  id,
		userID:              userID,
		name:                name,
		currencyCode:        currencyCode,
		accountType:         accountType,
		openingBalanceCents: openingBalanceCents,
		openingBalanceAt:    openingBalanceAt,
		includeInPosition:   includeInPosition,
		createdAt:           createdAt,
		updatedAt:           updatedAt,
		archivedAt:          archivedAt,
		version:             version,
	}
}

func (a *Account) Update(input UpdateInput, now time.Time) error {
	name, err := normalizeName(input.Name)
	if err != nil {
		return err
	}
	accountType, err := ParseType(input.Type)
	if err != nil {
		return err
	}
	a.name = name
	a.accountType = accountType
	a.openingBalanceCents = input.OpeningBalanceCents
	a.includeInPosition = input.IncludeInPosition
	a.updatedAt = now
	return nil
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

func (a Account) UserID() uuid.UUID { return a.userID }

func (a Account) Name() string {
	return a.name
}

func (a Account) CurrencyCode() string {
	return a.currencyCode
}

func (a Account) Type() Type { return a.accountType }

func (a Account) OpeningBalanceCents() int64 { return a.openingBalanceCents }

func (a Account) OpeningBalanceAt() time.Time { return a.openingBalanceAt }

func (a Account) IncludeInPosition() bool { return a.includeInPosition }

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
