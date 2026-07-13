package profile

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Get(context.Context, uuid.UUID) (View, error)
	Save(context.Context, uuid.UUID, Update) (View, error)
}
