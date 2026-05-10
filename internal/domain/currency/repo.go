package currency

import (
	"context"

	"github.com/google/uuid"
)

type Adder interface {
	Add(ctx context.Context, currency *Currency) error
}

type Finder interface {
	FindByUUID(ctx context.Context, uuid uuid.UUID) (*Currency, error)
	FindByCode(ctx context.Context, code string) (*Currency, error)
}

type Repository interface {
	Adder
	Finder
}
