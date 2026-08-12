package transactions

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type WriteRepository interface {
	Create(context.Context, Transaction) error
	Get(context.Context, uuid.UUID, uuid.UUID) (Transaction, error)
	Update(context.Context, Transaction) error
	Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error
}

type ReadRepository interface {
	GetView(context.Context, uuid.UUID, uuid.UUID) (View, error)
	List(context.Context, uuid.UUID, Filter, pagination.Page) (pagination.Result[View], error)
	ListAccountActivity(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		pagination.Page,
	) (pagination.Result[View], error)
}
