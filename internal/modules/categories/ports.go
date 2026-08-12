package categories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type WriteRepository interface {
	Create(context.Context, Category) error
	Get(context.Context, uuid.UUID, uuid.UUID) (Category, error)
	Update(context.Context, Category) error
	Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error
}

type ReadRepository interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (Category, error)
	List(context.Context, uuid.UUID, pagination.Page) (pagination.Result[Category], error)
}
