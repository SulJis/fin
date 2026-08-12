package profile

import (
	"context"

	"github.com/google/uuid"
)

type WriteRepository interface {
	Save(context.Context, uuid.UUID, Update) (View, error)
}

type ReadRepository interface {
	Get(context.Context, uuid.UUID) (View, error)
}
