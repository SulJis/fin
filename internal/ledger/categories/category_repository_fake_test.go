package categories_test

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/ledger/categories"
	"github.com/suljis/fin/internal/pagination"
)

type categoryRepositoryFake struct{ created categories.Category }

func (r *categoryRepositoryFake) Create(_ context.Context, value categories.Category) error {
	r.created = value
	return nil
}

func (r *categoryRepositoryFake) Get(_ context.Context, userID, id uuid.UUID) (categories.Category, error) {
	return categories.Category{ID: id, UserID: userID, Name: "Old", Type: categories.Expense}, nil
}

func (r *categoryRepositoryFake) List(_ context.Context, _ uuid.UUID, page pagination.Page) (pagination.Result[categories.Category], error) {
	return pagination.Result[categories.Category]{Page: page}, nil
}

func (r *categoryRepositoryFake) Update(_ context.Context, value categories.Category) error {
	r.created = value
	return nil
}

func (r *categoryRepositoryFake) Delete(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}
