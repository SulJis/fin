package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/pagination"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) queries(ctx context.Context) *Queries {
	return New(transactionpostgres.Resolve(ctx, r.db))
}

func (r *Repository) Add(ctx context.Context, account accounts.Account) (accounts.Account, error) {
	row, err := r.queries(ctx).AddAccount(ctx, AddAccountParams{
		ID:           pgUUID(account.ID()),
		Name:         account.Name(),
		CurrencyCode: account.CurrencyCode(),
		CreatedAt:    pgTime(account.CreatedAt()),
		UpdatedAt:    pgTime(account.UpdatedAt()),
		Version:      account.Version(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.Account{}, accounts.ErrCurrencyNotFound
	}
	if err != nil {
		return accounts.Account{}, fmt.Errorf("add account: %w", err)
	}
	return fromAdd(row), nil
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (accounts.Account, error) {
	row, err := r.queries(ctx).GetAccountForWrite(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.Account{}, accounts.ErrNotFound
	}
	if err != nil {
		return accounts.Account{}, fmt.Errorf("get account: %w", err)
	}
	return fromWriteGet(row), nil
}

func (r *Repository) Save(ctx context.Context, account accounts.Account) (accounts.Account, error) {
	row, err := r.queries(ctx).SaveAccount(ctx, SaveAccountParams{
		ID:         pgUUID(account.ID()),
		Name:       account.Name(),
		ArchivedAt: pgTimePtr(account.ArchivedAt()),
		UpdatedAt:  pgTime(account.UpdatedAt()),
		Version:    account.Version(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.Account{}, r.missedMutation(ctx, account)
	}
	if err != nil {
		return accounts.Account{}, fmt.Errorf("save account: %w", err)
	}
	return fromWriteSave(row), nil
}

func (r *Repository) Remove(ctx context.Context, account accounts.Account) error {
	affected, err := r.queries(ctx).RemoveAccount(ctx, RemoveAccountParams{
		ID:      pgUUID(account.ID()),
		Version: account.Version(),
	})
	if err != nil {
		return fmt.Errorf("remove account: %w", err)
	}
	if affected == 0 {
		return r.missedMutation(ctx, account)
	}
	return nil
}

func (r *Repository) GetView(ctx context.Context, id uuid.UUID) (accounts.AccountView, error) {
	row, err := r.queries(ctx).GetAccountView(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.AccountView{}, accounts.ErrNotFound
	}
	if err != nil {
		return accounts.AccountView{}, fmt.Errorf("get account view: %w", err)
	}
	return viewFromGet(row), nil
}

func (r *Repository) List(
	ctx context.Context,
	page pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	rows, err := r.queries(ctx).ListAccountViews(ctx, ListAccountViewsParams{
		PageOffset: int32(page.Offset()),
		PageSize:   int32(page.Size),
	})
	if err != nil {
		return pagination.Result[accounts.AccountView]{}, fmt.Errorf("list accounts: %w", err)
	}
	items := make([]accounts.AccountView, len(rows))
	total := 0
	for i, row := range rows {
		items[i] = viewFromList(row)
		total = int(row.Total)
	}
	return pagination.Result[accounts.AccountView]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) missedMutation(ctx context.Context, account accounts.Account) error {
	version, err := r.queries(ctx).GetAccountVersion(ctx, pgUUID(account.ID()))
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check account version: %w", err)
	}
	if version != account.Version() {
		return accounts.ErrConflict
	}
	return accounts.ErrNotFound
}

func pgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func pgTime(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func pgTimePtr(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgTime(*value)
}

func timePtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time
	return &result
}

func restoreWriteWithCurrency(
	id pgtype.UUID,
	name string,
	createdAt, updatedAt, archivedAt pgtype.Timestamptz,
	version int64,
	code string,
) accounts.Account {
	return accounts.Restore(
		uuid.UUID(id.Bytes), name, code, createdAt.Time, updatedAt.Time, timePtr(archivedAt), version,
	)
}

func fromAdd(row AddAccountRow) accounts.Account {
	return restoreWriteWithCurrency(
		row.ID, row.Name, row.CreatedAt, row.UpdatedAt, row.ArchivedAt, row.Version, row.Code,
	)
}

func fromWriteGet(row GetAccountForWriteRow) accounts.Account {
	return restoreWriteWithCurrency(
		row.ID, row.Name, row.CreatedAt, row.UpdatedAt, row.ArchivedAt, row.Version, row.Code,
	)
}

func fromWriteSave(row SaveAccountRow) accounts.Account {
	return restoreWriteWithCurrency(
		row.ID, row.Name, row.CreatedAt, row.UpdatedAt, row.ArchivedAt, row.Version, row.Code,
	)
}

func viewFromGet(row GetAccountViewRow) accounts.AccountView {
	return accounts.AccountView{
		UUID: uuid.UUID(row.ID.Bytes), Name: row.Name, Archived: row.ArchivedAt.Valid,
		Currency: accounts.CurrencyView{Name: row.CurrencyName, Symbol: row.Symbol, Code: row.Code},
	}
}

func viewFromList(row ListAccountViewsRow) accounts.AccountView {
	return accounts.AccountView{
		UUID: uuid.UUID(row.ID.Bytes), Name: row.Name, Archived: row.ArchivedAt.Valid,
		Currency: accounts.CurrencyView{Name: row.CurrencyName, Symbol: row.Symbol, Code: row.Code},
	}
}
