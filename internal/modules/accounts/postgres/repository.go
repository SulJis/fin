package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
		ID:     pgUUID(account.ID()),
		UserID: pgUUID(account.UserID()),
		Name:   account.Name(),
		AccountType: AccountType(
			account.Type(),
		),
		OpeningBalanceCents: account.OpeningBalanceCents(),
		OpeningBalanceAt: pgTime(
			account.OpeningBalanceAt(),
		),
		IncludeInPosition: account.IncludeInPosition(),
		CurrencyCode:      account.CurrencyCode(),
		CreatedAt:         pgTime(account.CreatedAt()),
		UpdatedAt:         pgTime(account.UpdatedAt()),
		Version:           account.Version(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.Account{}, accounts.ErrCurrencyNotFound
	}
	if err != nil {
		return accounts.Account{}, fmt.Errorf("add account: %w", err)
	}
	return fromAdd(row), nil
}

func (r *Repository) Get(ctx context.Context, userID, id uuid.UUID) (accounts.Account, error) {
	row, err := r.queries(ctx).
		GetAccountForWrite(ctx, GetAccountForWriteParams{ID: pgUUID(id), UserID: pgUUID(userID)})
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
		ID:     pgUUID(account.ID()),
		UserID: pgUUID(account.UserID()),
		Name:   account.Name(),
		AccountType: AccountType(
			account.Type(),
		),
		OpeningBalanceCents: account.OpeningBalanceCents(),
		IncludeInPosition:   account.IncludeInPosition(),
		ArchivedAt:          pgTimePtr(account.ArchivedAt()),
		UpdatedAt:           pgTime(account.UpdatedAt()),
		Version:             account.Version(),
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
		ID: pgUUID(account.ID()), UserID: pgUUID(account.UserID()),
		Version: account.Version(),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return accounts.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("remove account: %w", err)
	}
	if affected == 0 {
		return r.missedMutation(ctx, account)
	}
	return nil
}

func (r *Repository) GetView(
	ctx context.Context,
	userID, id uuid.UUID,
) (accounts.AccountView, error) {
	row, err := r.queries(ctx).
		GetAccountView(ctx, GetAccountViewParams{ID: pgUUID(id), UserID: pgUUID(userID)})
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
	userID uuid.UUID,
	filter accounts.Filter,
	page pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	rows, err := r.queries(ctx).ListAccountViews(ctx, ListAccountViewsParams{
		UserID: pgUUID(userID), Search: optionalText(filter.Search),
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

func (r *Repository) Position(
	ctx context.Context,
	userID uuid.UUID,
) ([]accounts.CurrencyPosition, error) {
	rows, err := r.queries(ctx).AccountPositionByCurrency(ctx, pgUUID(userID))
	if err != nil {
		return nil, fmt.Errorf("account position: %w", err)
	}
	result := make([]accounts.CurrencyPosition, len(rows))
	for i, row := range rows {
		result[i] = accounts.CurrencyPosition{
			Code:         row.Code,
			Name:         row.Name,
			Symbol:       row.Symbol,
			BalanceCents: row.BalanceCents,
			AccountCount: int(row.AccountCount),
		}
	}
	return result, nil
}

func (r *Repository) PositionReport(
	ctx context.Context,
	userID uuid.UUID,
	currencyCode string,
	from, asOf time.Time,
	accountLimit int,
) (accounts.PositionReport, error) {
	historyRows, err := r.queries(ctx).PositionHistory(ctx, PositionHistoryParams{
		HistoryFrom: pgTime(
			from,
		),
		AsOf:         pgTime(asOf),
		UserID:       pgUUID(userID),
		CurrencyCode: currencyCode,
	})
	if err != nil {
		return accounts.PositionReport{}, fmt.Errorf("position history: %w", err)
	}
	accountRows, err := r.queries(ctx).LargestAccountPositions(ctx, LargestAccountPositionsParams{
		CurrencyCode: currencyCode,
		AsOf:         pgTime(asOf),
		UserID:       pgUUID(userID),
		AccountLimit: int32(accountLimit),
	})
	if err != nil {
		return accounts.PositionReport{}, fmt.Errorf("largest account positions: %w", err)
	}
	report := accounts.PositionReport{
		History:  make([]accounts.PositionPoint, len(historyRows)),
		Accounts: make([]accounts.AccountPosition, len(accountRows)),
	}
	for i, row := range historyRows {
		report.History[i] = accounts.PositionPoint{At: row.At.Time, BalanceCents: row.BalanceCents}
	}
	for i, row := range accountRows {
		report.Accounts[i] = accounts.AccountPosition{
			UUID: uuid.UUID(row.ID.Bytes), Name: row.Name, BalanceCents: row.BalanceCents,
		}
	}
	return report, nil
}

func (r *Repository) missedMutation(ctx context.Context, account accounts.Account) error {
	params := GetAccountVersionParams{
		ID: pgUUID(account.ID()), UserID: pgUUID(account.UserID()),
	}
	version, err := r.queries(ctx).GetAccountVersion(ctx, params)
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
	id, userID pgtype.UUID,
	name string,
	accountType AccountType, openingBalanceCents int64, openingBalanceAt pgtype.Timestamptz,
	includeInPosition bool,
	createdAt, updatedAt, archivedAt pgtype.Timestamptz,
	version int64,
	code string,
) accounts.Account {
	return accounts.Restore(
		uuid.UUID(id.Bytes), uuid.UUID(userID.Bytes), name, code, accounts.Type(accountType),
		openingBalanceCents, openingBalanceAt.Time, includeInPosition,
		createdAt.Time, updatedAt.Time, timePtr(archivedAt), version,
	)
}

func fromAdd(row AddAccountRow) accounts.Account {
	return restoreWriteWithCurrency(
		row.ID,
		row.UserID,
		row.Name,
		row.AccountType,
		row.OpeningBalanceCents,
		row.OpeningBalanceAt,
		row.IncludeInPosition,
		row.CreatedAt,
		row.UpdatedAt,
		row.ArchivedAt,
		row.Version,
		row.Code,
	)
}

func fromWriteGet(row GetAccountForWriteRow) accounts.Account {
	return restoreWriteWithCurrency(
		row.ID,
		row.UserID,
		row.Name,
		row.AccountType,
		row.OpeningBalanceCents,
		row.OpeningBalanceAt,
		row.IncludeInPosition,
		row.CreatedAt,
		row.UpdatedAt,
		row.ArchivedAt,
		row.Version,
		row.Code,
	)
}

func fromWriteSave(row SaveAccountRow) accounts.Account {
	return restoreWriteWithCurrency(
		row.ID,
		row.UserID,
		row.Name,
		row.AccountType,
		row.OpeningBalanceCents,
		row.OpeningBalanceAt,
		row.IncludeInPosition,
		row.CreatedAt,
		row.UpdatedAt,
		row.ArchivedAt,
		row.Version,
		row.Code,
	)
}

func viewFromGet(row GetAccountViewRow) accounts.AccountView {
	return accounts.AccountView{
		UUID:                uuid.UUID(row.ID.Bytes),
		UserID:              uuid.UUID(row.UserID.Bytes),
		Name:                row.Name,
		Type:                accounts.Type(row.AccountType),
		Archived:            row.ArchivedAt.Valid,
		OpeningBalanceCents: row.OpeningBalanceCents,
		OpeningBalanceAt:    row.OpeningBalanceAt.Time,
		IncludeInPosition:   row.IncludeInPosition,
		CurrentBalanceCents: int64(row.CurrentBalanceCents),
		LastActivityAt:      timePtr(row.LastActivityAt),
		TransactionCount:    int(row.TransactionCount),
		Currency: accounts.CurrencyView{
			Name:   row.CurrencyName,
			Symbol: row.Symbol,
			Code:   row.Code,
		},
	}
}

func viewFromList(row ListAccountViewsRow) accounts.AccountView {
	return accounts.AccountView{
		UUID:                uuid.UUID(row.ID.Bytes),
		UserID:              uuid.UUID(row.UserID.Bytes),
		Name:                row.Name,
		Type:                accounts.Type(row.AccountType),
		Archived:            row.ArchivedAt.Valid,
		OpeningBalanceCents: row.OpeningBalanceCents,
		OpeningBalanceAt:    row.OpeningBalanceAt.Time,
		IncludeInPosition:   row.IncludeInPosition,
		CurrentBalanceCents: int64(row.CurrentBalanceCents),
		LastActivityAt:      timePtr(row.LastActivityAt),
		TransactionCount:    int(row.TransactionCount),
		Currency: accounts.CurrencyView{
			Name:   row.CurrencyName,
			Symbol: row.Symbol,
			Code:   row.Code,
		},
	}
}

func optionalText(value string) pgtype.Text {
	value = strings.TrimSpace(value)
	return pgtype.Text{String: value, Valid: value != ""}
}
