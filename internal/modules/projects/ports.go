package projects

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type WriteRepository interface {
	Create(context.Context, Project) error
	Get(context.Context, uuid.UUID, uuid.UUID) (Project, error)
	Update(context.Context, Project) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
	SaveItem(context.Context, Item, bool) error
	DeleteItem(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
	Link(context.Context, Link) error
	Unlink(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
}
type ReadRepository interface {
	List(context.Context, uuid.UUID, pagination.Page) (pagination.Result[View], error)
	GetView(context.Context, uuid.UUID, uuid.UUID) (View, error)
	Items(context.Context, uuid.UUID, uuid.UUID, pagination.Page) (pagination.Result[Item], error)
	Activity(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		pagination.Page,
	) (pagination.Result[Activity], error)
	Candidates(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		pagination.Page,
	) (pagination.Result[Activity], error)
}
