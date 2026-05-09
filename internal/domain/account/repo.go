package account

import (
	"context"

	"github.com/google/uuid"
)

type Adder interface {
	Add(ctx context.Context, account *Account) error
}

type Finder interface {
	FindByUUID(ctx context.Context, uuid uuid.UUID) (*Account, error)
}

type Saver interface {
	Save(ctx context.Context, account *Account) error
}

type Repository interface {
	Adder
	Finder
	Saver
}
