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

type TransferWriteRepository interface {
	CreateTransfer(context.Context, Transfer) error
	GetTransfer(context.Context, uuid.UUID, uuid.UUID) (Transfer, error)
	UpdateTransfer(context.Context, Transfer) error
	DeleteTransfer(context.Context, uuid.UUID, uuid.UUID, time.Time) error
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

type TransferReadRepository interface {
	GetTransferView(context.Context, uuid.UUID, uuid.UUID) (TransferView, error)
	LatestRate(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, time.Time) (RateSuggestion, error)
}

type LedgerReadRepository interface {
	ListLedger(context.Context, uuid.UUID, Filter, pagination.Page) (pagination.Result[LedgerEvent], error)
}
