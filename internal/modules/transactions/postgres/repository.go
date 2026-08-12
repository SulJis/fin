package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/pagination"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) queries(ctx context.Context) *Queries {
	return New(transactionpostgres.Resolve(ctx, r.db))
}

func (r *Repository) Create(ctx context.Context, tx transactions.Transaction) error {
	err := r.queries(ctx).CreateTransaction(ctx, CreateTransactionParams{
		ID:        pgUUID(tx.ID),
		UserID:    pgUUID(tx.UserID),
		AccountID: pgUUID(tx.AccountID),
		CategoryID: pgUUID(
			tx.CategoryID,
		),
		Type:        TransactionType(tx.Type),
		AmountCents: tx.AmountCents,
		OccurredAt: pgTime(
			tx.OccurredAt,
		),
		Description: pgText(tx.Description),
		CreatedAt:   pgTime(tx.CreatedAt),
		UpdatedAt:   pgTime(tx.UpdatedAt),
	})
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}
	return nil
}

func (r *Repository) Get(
	ctx context.Context,
	userID, id uuid.UUID,
) (transactions.Transaction, error) {
	params := GetTransactionForUpdateParams{ID: pgUUID(id), UserID: pgUUID(userID)}
	row, err := r.queries(ctx).GetTransactionForUpdate(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return transactions.Transaction{}, transactions.ErrNotFound
	}
	if err != nil {
		return transactions.Transaction{}, fmt.Errorf("get transaction for update: %w", err)
	}
	return transaction(row.ID, row.UserID, row.AccountID, row.CategoryID, row.Type, row.AmountCents,
		row.OccurredAt, row.Description, row.CreatedAt, row.UpdatedAt), nil
}

func (r *Repository) GetView(ctx context.Context, userID, id uuid.UUID) (transactions.View, error) {
	row, err := r.queries(ctx).
		GetTransaction(ctx, GetTransactionParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return transactions.View{}, transactions.ErrNotFound
	}
	if err != nil {
		return transactions.View{}, fmt.Errorf("get transaction: %w", err)
	}
	return view(
		row.ID,
		row.UserID,
		row.AccountID,
		row.CategoryID,
		row.Type,
		row.AmountCents,
		row.OccurredAt,
		row.Description,
		row.CreatedAt,
		row.UpdatedAt,
		row.AccountName,
		row.CategoryName,
		row.CurrencyCode,
		row.CurrencyName,
		row.CurrencySymbol,
	), nil
}

func (r *Repository) List(
	ctx context.Context,
	userID uuid.UUID,
	filter transactions.Filter,
	page pagination.Page,
) (pagination.Result[transactions.View], error) {
	params := ListTransactionsParams{
		UserID: pgUUID(
			userID,
		),
		AccountID:  optionalUUID(filter.AccountID),
		CategoryID: optionalUUID(filter.CategoryID),
		Type: NullTransactionType{
			TransactionType: TransactionType(filter.Type),
			Valid:           filter.Type != "",
		},
		OccurredFrom: optionalTime(
			filter.From,
		),
		OccurredTo: optionalTime(filter.To),
		PageOffset: int32(page.Offset()),
		PageSize:   int32(page.Size),
	}
	rows, err := r.queries(ctx).ListTransactions(ctx, params)
	if err != nil {
		return pagination.Result[transactions.View]{}, fmt.Errorf("list transactions: %w", err)
	}
	items := make([]transactions.View, len(rows))
	total := 0
	for i, row := range rows {
		items[i] = view(
			row.ID,
			row.UserID,
			row.AccountID,
			row.CategoryID,
			row.Type,
			row.AmountCents,
			row.OccurredAt,
			row.Description,
			row.CreatedAt,
			row.UpdatedAt,
			row.AccountName,
			row.CategoryName,
			row.CurrencyCode,
			row.CurrencyName,
			row.CurrencySymbol,
		)
		items[i].BalanceAfterCents = row.BalanceAfterCents
		total = int(row.Total)
	}
	return pagination.Result[transactions.View]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) ListAccountActivity(
	ctx context.Context,
	userID, accountID uuid.UUID,
	page pagination.Page,
) (pagination.Result[transactions.View], error) {
	rows, err := r.queries(ctx).ListAccountActivity(ctx, ListAccountActivityParams{
		UserID: pgUUID(userID), AccountID: pgUUID(accountID),
		PageOffset: int32(page.Offset()), PageSize: int32(page.Size),
	})
	if err != nil {
		return pagination.Result[transactions.View]{}, fmt.Errorf("list account activity: %w", err)
	}
	items := make([]transactions.View, len(rows))
	total := 0
	for i, row := range rows {
		items[i] = view(
			row.ID,
			row.UserID,
			row.AccountID,
			row.CategoryID,
			row.Type,
			row.AmountCents,
			row.OccurredAt,
			row.Description,
			row.CreatedAt,
			row.UpdatedAt,
			row.AccountName,
			row.CategoryName,
			row.CurrencyCode,
			row.CurrencyName,
			row.CurrencySymbol,
		)
		items[i].BalanceAfterCents = row.BalanceAfterCents
		total = int(row.Total)
	}
	return pagination.Result[transactions.View]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) Update(ctx context.Context, tx transactions.Transaction) error {
	count, err := r.queries(ctx).UpdateTransaction(ctx, UpdateTransactionParams{
		AccountID:  pgUUID(tx.AccountID),
		CategoryID: pgUUID(tx.CategoryID),
		Type: TransactionType(
			tx.Type,
		),
		AmountCents: tx.AmountCents,
		OccurredAt:  pgTime(tx.OccurredAt),
		Description: pgText(tx.Description),
		UpdatedAt:   pgTime(tx.UpdatedAt),
		ID:          pgUUID(tx.ID),
		UserID:      pgUUID(tx.UserID),
	})
	if err != nil {
		return fmt.Errorf("update transaction: %w", err)
	}
	if count == 0 {
		return transactions.ErrNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, userID, id uuid.UUID, deletedAt time.Time) error {
	params := DeleteTransactionParams{
		DeletedAt: pgTime(deletedAt), ID: pgUUID(id), UserID: pgUUID(userID),
	}
	count, err := r.queries(ctx).DeleteTransaction(ctx, params)
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}
	if count == 0 {
		return transactions.ErrNotFound
	}
	return nil
}

func view(
	id, userID, accountID, categoryID pgtype.UUID,
	t TransactionType,
	cents int64,
	occurred pgtype.Timestamptz,
	description pgtype.Text,
	created, updated pgtype.Timestamptz,
	accountName, categoryName, code, currencyName, symbol string,
) transactions.View {
	return transactions.View{
		Transaction: transaction(
			id,
			userID,
			accountID,
			categoryID,
			t,
			cents,
			occurred,
			description,
			created,
			updated,
		),
		AccountName:    accountName,
		CategoryName:   categoryName,
		CurrencyCode:   code,
		CurrencyName:   currencyName,
		CurrencySymbol: symbol,
	}
}

func transaction(
	id, userID, accountID, categoryID pgtype.UUID,
	t TransactionType,
	cents int64,
	occurred pgtype.Timestamptz,
	description pgtype.Text,
	created, updated pgtype.Timestamptz,
) transactions.Transaction {
	return transactions.Transaction{
		ID: uuid.UUID(
			id.Bytes,
		),
		UserID:    uuid.UUID(userID.Bytes),
		AccountID: uuid.UUID(accountID.Bytes),
		CategoryID: uuid.UUID(
			categoryID.Bytes,
		),
		Type:        transactions.Type(t),
		AmountCents: cents,
		OccurredAt:  occurred.Time,
		Description: description.String,
		CreatedAt:   created.Time,
		UpdatedAt:   updated.Time,
	}
}
func pgUUID(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }
func optionalUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgUUID(*id)
}

func pgTime(
	value time.Time,
) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func optionalTime(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgTime(*value)
}
func pgText(value string) pgtype.Text { return pgtype.Text{String: value, Valid: value != ""} }
