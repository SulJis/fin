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

	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/pagination"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func (r *Repository) queries(ctx context.Context) *Queries {
	return New(transactionpostgres.Resolve(ctx, r.db))
}

func (r *Repository) Create(ctx context.Context, currency currencies.Currency) error {
	err := r.queries(ctx).CreateCurrency(ctx, CreateCurrencyParams{
		ID: pgUUID(currency.ID), Code: currency.Code, Name: currency.Name, Symbol: currency.Symbol,
		CreatedAt: pgTime(currency.CreatedAt), UpdatedAt: pgTime(currency.UpdatedAt),
	})
	if uniqueViolation(err) {
		return currencies.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("create currency: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, code string) (currencies.Currency, error) {
	row, err := r.queries(ctx).GetCurrency(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return currencies.Currency{}, currencies.ErrNotFound
	}
	if err != nil {
		return currencies.Currency{}, fmt.Errorf("get currency: %w", err)
	}
	return currencies.Currency{
		ID: uuid.UUID(row.ID.Bytes), Code: row.Code, Name: row.Name, Symbol: row.Symbol,
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *Repository) Update(
	ctx context.Context,
	currentCode string,
	currency currencies.Currency,
) error {
	count, err := r.queries(ctx).UpdateCurrency(ctx, UpdateCurrencyParams{
		Code: currency.Code, Name: currency.Name, Symbol: currency.Symbol,
		UpdatedAt: pgTime(currency.UpdatedAt), CurrentCode: currentCode,
	})
	if uniqueViolation(err) {
		return currencies.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("update currency: %w", err)
	}
	if count == 0 {
		return currencies.ErrNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, code string, deletedAt time.Time) error {
	count, err := r.queries(ctx).
		DeleteCurrency(ctx, DeleteCurrencyParams{DeletedAt: pgTime(deletedAt), Code: code})
	if err != nil {
		return fmt.Errorf("delete currency: %w", err)
	}
	if count > 0 {
		return nil
	}
	if _, err = r.Get(ctx, code); err == nil {
		return currencies.ErrConflict
	}
	return err
}

func NewRepository(db DBTX) *Repository {
	return &Repository{db: db}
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

func (r *Repository) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[currencies.CurrencyView], error) {
	rows, err := r.queries(ctx).ListCurrencyViews(ctx, ListCurrencyViewsParams{
		PageOffset: int32(page.Offset()),
		PageSize:   int32(page.Size),
	})
	if err != nil {
		return pagination.Result[currencies.CurrencyView]{}, fmt.Errorf("list currencies: %w", err)
	}
	items := make([]currencies.CurrencyView, len(rows))
	total := 0
	for i, row := range rows {
		items[i] = currencies.CurrencyView{Name: row.Name, Symbol: row.Symbol, Code: row.Code}
		total = int(row.Total)
	}
	return pagination.Result[currencies.CurrencyView]{Items: items, Total: total, Page: page}, nil
}
