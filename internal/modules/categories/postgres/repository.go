package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/pagination"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) queries(ctx context.Context) *Queries {
	return New(transactionpostgres.Resolve(ctx, r.db))
}

func (r *Repository) Create(ctx context.Context, category categories.Category) error {
	err := r.queries(ctx).CreateCategory(ctx, CreateCategoryParams{
		ID:     pgUUID(category.ID),
		UserID: pgUUID(category.UserID),
		Name:   category.Name,
		Type: TransactionType(
			category.Type,
		),
		CreatedAt: pgTime(category.CreatedAt),
		UpdatedAt: pgTime(category.UpdatedAt),
	})
	if uniqueViolation(err) {
		return categories.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("create category: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (categories.Category, error) {
	row, err := r.queries(ctx).
		GetCategory(ctx, GetCategoryParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return categories.Category{}, categories.ErrNotFound
	}
	if err != nil {
		return categories.Category{}, fmt.Errorf("get category: %w", err)
	}
	return fromCategory(row.ID, row.UserID, row.Name, row.Type, row.CreatedAt, row.UpdatedAt), nil
}

func (r *Repository) List(
	ctx context.Context,
	userID uuid.UUID,
	page pagination.Page,
) (pagination.Result[categories.Category], error) {
	params := ListCategoriesParams{
		UserID: pgUUID(userID), PageOffset: int32(page.Offset()), PageSize: int32(page.Size),
	}
	rows, err := r.queries(ctx).ListCategories(ctx, params)
	if err != nil {
		return pagination.Result[categories.Category]{}, fmt.Errorf("list categories: %w", err)
	}
	items := make([]categories.Category, len(rows))
	total := 0
	for i, row := range rows {
		items[i] = fromCategory(
			row.ID,
			row.UserID,
			row.Name,
			row.Type,
			row.CreatedAt,
			row.UpdatedAt,
		)
		total = int(row.Total)
	}
	return pagination.Result[categories.Category]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) Update(ctx context.Context, category categories.Category) error {
	count, err := r.queries(ctx).UpdateCategory(ctx, UpdateCategoryParams{
		Name: category.Name,
		Type: TransactionType(category.Type),
		UpdatedAt: pgTime(
			category.UpdatedAt,
		),
		ID:     pgUUID(category.ID),
		UserID: pgUUID(category.UserID),
	})
	if uniqueViolation(err) {
		return categories.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}
	if count > 0 {
		return nil
	}
	if _, err = r.Get(ctx, category.UserID, category.ID); err == nil {
		return categories.ErrConflict
	}
	return err
}

func (r *Repository) Delete(ctx context.Context, userID, id uuid.UUID, deletedAt time.Time) error {
	params := DeleteCategoryParams{
		DeletedAt: pgTime(deletedAt), ID: pgUUID(id), UserID: pgUUID(userID),
	}
	count, err := r.queries(ctx).DeleteCategory(ctx, params)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if count > 0 {
		return nil
	}
	if _, err = r.Get(ctx, userID, id); err == nil {
		return categories.ErrConflict
	}
	return err
}

func fromCategory(
	id, userID pgtype.UUID,
	name string,
	t TransactionType,
	createdAt, updatedAt pgtype.Timestamptz,
) categories.Category {
	return categories.Category{
		ID: uuid.UUID(id.Bytes), UserID: uuid.UUID(userID.Bytes), Name: name,
		Type: categories.Type(t), CreatedAt: createdAt.Time, UpdatedAt: updatedAt.Time,
	}
}
func pgUUID(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

func pgTime(
	value time.Time,
) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func uniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
