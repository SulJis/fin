package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
		Description:  pgText(tx.Description),
		CreatedAt:    pgTime(tx.CreatedAt),
		UpdatedAt:    pgTime(tx.UpdatedAt),
		TransferID:   optionalUUIDValue(tx.TransferID),
		TransferRole: optionalTransferRole(tx.TransferRole),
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
			row.CategoryName.String,
			row.CurrencyCode,
			row.CurrencyName,
			row.CurrencySymbol,
		)
		items[i].BalanceAfterCents = row.BalanceAfterCents
		total = int(row.Total)
	}
	return pagination.Result[transactions.View]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) CreateTransfer(ctx context.Context, transfer transactions.Transfer) error {
	if err := r.queries(ctx).CreateTransfer(ctx, transferParams(transfer)); err != nil {
		return fmt.Errorf("create transfer: %w", err)
	}
	for _, entry := range transferEntries(transfer) {
		if err := r.upsertTransferEntry(ctx, entry); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) GetTransfer(
	ctx context.Context,
	userID, id uuid.UUID,
) (transactions.Transfer, error) {
	row, err := r.queries(ctx).GetTransferRecord(ctx, GetTransferRecordParams{
		ID: pgUUID(id), UserID: pgUUID(userID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return transactions.Transfer{}, transactions.ErrTransferNotFound
	}
	if err != nil {
		return transactions.Transfer{}, fmt.Errorf("get transfer: %w", err)
	}
	return transferFromRecord(row), nil
}

func (r *Repository) UpdateTransfer(ctx context.Context, transfer transactions.Transfer) error {
	count, err := r.queries(ctx).UpdateTransfer(ctx, UpdateTransferParams{
		ExchangeRate:   numeric(transfer.ExchangeRate),
		CommissionSide: optionalCommissionSide(transfer.CommissionSide),
		OccurredAt:     pgTime(transfer.OccurredAt), Description: pgText(transfer.Description),
		UpdatedAt: pgTime(transfer.UpdatedAt), ID: pgUUID(transfer.ID), UserID: pgUUID(transfer.UserID),
	})
	if err != nil {
		return fmt.Errorf("update transfer: %w", err)
	}
	if count == 0 {
		return transactions.ErrTransferNotFound
	}
	if err = r.queries(ctx).SoftDeleteTransferEntries(ctx, SoftDeleteTransferEntriesParams{
		DeletedAt: pgTime(transfer.UpdatedAt), TransferID: pgUUID(transfer.ID), UserID: pgUUID(transfer.UserID),
	}); err != nil {
		return fmt.Errorf("replace transfer entries: %w", err)
	}
	for _, entry := range transferEntries(transfer) {
		if err = r.upsertTransferEntry(ctx, entry); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) DeleteTransfer(
	ctx context.Context,
	userID, id uuid.UUID,
	deletedAt time.Time,
) error {
	if err := r.queries(ctx).SoftDeleteTransferEntries(ctx, SoftDeleteTransferEntriesParams{
		DeletedAt: pgTime(deletedAt), TransferID: pgUUID(id), UserID: pgUUID(userID),
	}); err != nil {
		return fmt.Errorf("delete transfer entries: %w", err)
	}
	count, err := r.queries(ctx).DeleteTransfer(ctx, DeleteTransferParams{
		DeletedAt: pgTime(deletedAt), ID: pgUUID(id), UserID: pgUUID(userID),
	})
	if err != nil {
		return fmt.Errorf("delete transfer: %w", err)
	}
	if count == 0 {
		return transactions.ErrTransferNotFound
	}
	return nil
}

func (r *Repository) GetTransferView(
	ctx context.Context,
	userID, id uuid.UUID,
) (transactions.TransferView, error) {
	row, err := r.queries(ctx).GetTransferView(ctx, GetTransferViewParams{
		ID: pgUUID(id), UserID: pgUUID(userID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return transactions.TransferView{}, transactions.ErrTransferNotFound
	}
	if err != nil {
		return transactions.TransferView{}, fmt.Errorf("get transfer view: %w", err)
	}
	transfer := transferFromView(row)
	return transfer, nil
}

func (r *Repository) ListLedger(
	ctx context.Context,
	userID uuid.UUID,
	filter transactions.Filter,
	page pagination.Page,
) (pagination.Result[transactions.LedgerEvent], error) {
	kind := filter.Kind
	if kind == "" && filter.Type != "" {
		kind = string(filter.Type)
	}
	rows, err := r.queries(ctx).ListLedgerEvents(ctx, ListLedgerEventsParams{
		PageOffset: int32(page.Offset()), PageSize: int32(page.Size), UserID: pgUUID(userID),
		AccountID: optionalUUID(filter.AccountID), CategoryID: optionalUUID(filter.CategoryID),
		Kind: pgText(kind), OccurredFrom: optionalTime(filter.From), OccurredTo: optionalTime(filter.To),
	})
	if err != nil {
		return pagination.Result[transactions.LedgerEvent]{}, fmt.Errorf("list ledger events: %w", err)
	}
	items := make([]transactions.LedgerEvent, 0, len(rows))
	for _, row := range rows {
		id := uuid.UUID(row.ID.Bytes)
		event := transactions.LedgerEvent{
			Kind: transactions.ActivityKind(row.Kind), OccurredAt: row.OccurredAt.Time,
		}
		switch event.Kind {
		case transactions.ActivityTransaction:
			item, queryErr := r.GetView(ctx, userID, id)
			if queryErr != nil {
				return pagination.Result[transactions.LedgerEvent]{}, queryErr
			}
			event.Transaction = &item
		case transactions.ActivityTransfer:
			item, queryErr := r.GetTransferView(ctx, userID, id)
			if queryErr != nil {
				return pagination.Result[transactions.LedgerEvent]{}, queryErr
			}
			event.Transfer = &item
		case transactions.ActivityInvestment:
			item, queryErr := r.getInvestmentMovementView(ctx, userID, id)
			if queryErr != nil {
				return pagination.Result[transactions.LedgerEvent]{}, queryErr
			}
			event.Transaction = &item
		}
		items = append(items, event)
	}
	total := 0
	if len(rows) > 0 {
		total = int(rows[0].Total)
	}
	return pagination.Result[transactions.LedgerEvent]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) LatestRate(
	ctx context.Context,
	userID, sourceAccountID, destinationAccountID uuid.UUID,
	asOf time.Time,
) (transactions.RateSuggestion, error) {
	row, err := r.queries(ctx).LatestTransferRate(ctx, LatestTransferRateParams{
		UserID: pgUUID(userID), SourceAccountID: pgUUID(sourceAccountID),
		DestinationAccountID: pgUUID(destinationAccountID), AsOf: pgTime(asOf),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return transactions.RateSuggestion{}, transactions.ErrTransferNotFound
	}
	if err != nil {
		return transactions.RateSuggestion{}, fmt.Errorf("latest transfer rate: %w", err)
	}
	return transactions.RateSuggestion{Rate: trimNumeric(numericText(row.ExchangeRate)), OccurredAt: row.OccurredAt.Time}, nil
}

func (r *Repository) upsertTransferEntry(ctx context.Context, entry transactions.Transaction) error {
	err := r.queries(ctx).UpsertTransferEntry(ctx, UpsertTransferEntryParams{
		ID: pgUUID(entry.ID), UserID: pgUUID(entry.UserID), AccountID: pgUUID(entry.AccountID),
		CategoryID: optionalUUIDValue(entry.CategoryID), Type: TransactionType(entry.Type),
		AmountCents: entry.AmountCents, OccurredAt: pgTime(entry.OccurredAt),
		Description: pgText(entry.Description), CreatedAt: pgTime(entry.CreatedAt), UpdatedAt: pgTime(entry.UpdatedAt),
		TransferID: pgUUID(entry.TransferID), TransferRole: optionalTransferRole(entry.TransferRole),
	})
	if err != nil {
		return fmt.Errorf("save transfer entry: %w", err)
	}
	return nil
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
			pgText(row.Description),
			row.CreatedAt,
			row.UpdatedAt,
			row.AccountName,
			row.CategoryName,
			row.CurrencyCode,
			row.CurrencyName,
			row.CurrencySymbol,
		)
		items[i].BalanceAfterCents = row.BalanceAfterCents
		items[i].TransferID = uuid.UUID(row.TransferID.Bytes)
		items[i].TransferRole = transactions.TransferRole(row.TransferRole)
		items[i].InvestmentPositionID = uuid.UUID(row.InvestmentPositionID.Bytes)
		items[i].InvestmentRole = string(row.InvestmentRole)
		total = int(row.Total)
	}
	return pagination.Result[transactions.View]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) getInvestmentMovementView(ctx context.Context, userID, id uuid.UUID) (transactions.View, error) {
	row, err := r.queries(ctx).GetInvestmentMovementView(ctx, GetInvestmentMovementViewParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if err != nil {
		return transactions.View{}, fmt.Errorf("get investment movement: %w", err)
	}
	item := view(row.ID, row.UserID, row.AccountID, pgtype.UUID{}, row.Type, row.AmountCents, row.OccurredAt, row.Description, row.CreatedAt, row.UpdatedAt, row.AccountName, row.CategoryName, row.CurrencyCode, row.CurrencyName, row.CurrencySymbol)
	item.BalanceAfterCents, item.InvestmentPositionID, item.InvestmentRole = row.BalanceAfterCents, uuid.UUID(row.InvestmentPositionID.Bytes), row.InvestmentRole
	return item, nil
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

func optionalUUIDValue(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgUUID(id)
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

func optionalTransferRole(role transactions.TransferRole) NullTransferEntryRole {
	return NullTransferEntryRole{
		TransferEntryRole: TransferEntryRole(role),
		Valid:             role != "",
	}
}

func optionalCommissionSide(side transactions.CommissionSide) NullTransferCommissionSide {
	return NullTransferCommissionSide{
		TransferCommissionSide: TransferCommissionSide(side),
		Valid:                  side != "",
	}
}

func numeric(value string) pgtype.Numeric {
	if value == "" {
		return pgtype.Numeric{}
	}
	var result pgtype.Numeric
	_ = result.Scan(value)
	return result
}

func transferParams(transfer transactions.Transfer) CreateTransferParams {
	return CreateTransferParams{
		ID: pgUUID(transfer.ID), UserID: pgUUID(transfer.UserID),
		ExchangeRate:   numeric(transfer.ExchangeRate),
		CommissionSide: optionalCommissionSide(transfer.CommissionSide),
		OccurredAt:     pgTime(transfer.OccurredAt), Description: pgText(transfer.Description),
		CreatedAt: pgTime(transfer.CreatedAt), UpdatedAt: pgTime(transfer.UpdatedAt),
	}
}

func transferEntries(transfer transactions.Transfer) []transactions.Transaction {
	entries := []transactions.Transaction{transfer.Source, transfer.Destination}
	if transfer.Commission != nil {
		entries = append(entries, *transfer.Commission)
	}
	return entries
}

func transferFromRecord(row GetTransferRecordRow) transactions.Transfer {
	transfer := transactions.Transfer{
		ID: uuid.UUID(row.ID.Bytes), UserID: uuid.UUID(row.UserID.Bytes),
		ExchangeRate:   trimNumeric(numericText(row.ExchangeRate)),
		CommissionSide: transactions.CommissionSide(row.CommissionSide.TransferCommissionSide),
		OccurredAt:     row.OccurredAt.Time, Description: row.Description.String,
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	}
	transfer.Source = transaction(
		row.SourceID, row.UserID, row.SourceAccountID, pgtype.UUID{}, TransactionTypeExpense,
		row.SourceAmountCents, row.OccurredAt, row.Description, row.SourceCreatedAt, row.UpdatedAt,
	)
	transfer.Source.TransferID, transfer.Source.TransferRole = transfer.ID, transactions.TransferSource
	transfer.Destination = transaction(
		row.DestinationID, row.UserID, row.DestinationAccountID, pgtype.UUID{}, TransactionTypeIncome,
		row.DestinationAmountCents, row.OccurredAt, row.Description, row.DestinationCreatedAt, row.UpdatedAt,
	)
	transfer.Destination.TransferID = transfer.ID
	transfer.Destination.TransferRole = transactions.TransferDestination
	if row.CommissionID.Valid {
		entry := transaction(
			row.CommissionID, row.UserID, row.CommissionAccountID, row.CommissionCategoryID,
			TransactionTypeExpense, row.CommissionAmountCents.Int64, row.OccurredAt, row.Description,
			row.CommissionCreatedAt, row.UpdatedAt,
		)
		entry.TransferID, entry.TransferRole = transfer.ID, transactions.TransferCommission
		transfer.Commission = &entry
	}
	return transfer
}

func transferFromView(row GetTransferViewRow) transactions.TransferView {
	record := GetTransferRecordRow{
		ID: row.ID, UserID: row.UserID, ExchangeRate: row.ExchangeRate,
		CommissionSide: row.CommissionSide, OccurredAt: row.OccurredAt,
		Description: row.Description, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		SourceID: row.SourceID, SourceAccountID: row.SourceAccountID,
		SourceAmountCents: row.SourceAmountCents, SourceCreatedAt: row.CreatedAt,
		DestinationID: row.DestinationID, DestinationAccountID: row.DestinationAccountID,
		DestinationAmountCents: row.DestinationAmountCents, DestinationCreatedAt: row.CreatedAt,
		CommissionID: row.CommissionID, CommissionAccountID: row.CommissionAccountID,
		CommissionCategoryID:  row.CommissionCategoryID,
		CommissionAmountCents: row.CommissionAmountCents, CommissionCreatedAt: row.CreatedAt,
	}
	return transactions.TransferView{
		Transfer:                     transferFromRecord(record),
		SourceAccountName:            row.SourceAccountName,
		SourceCurrencyCode:           row.SourceCurrencyCode,
		SourceCurrencySymbol:         row.SourceCurrencySymbol,
		DestinationAccountName:       row.DestinationAccountName,
		DestinationCurrencyCode:      row.DestinationCurrencyCode,
		DestinationCurrencySymbol:    row.DestinationCurrencySymbol,
		CommissionCategoryName:       row.CommissionCategoryName.String,
		SourceBalanceAfterCents:      row.SourceBalanceAfterCents,
		DestinationBalanceAfterCents: row.DestinationBalanceAfterCents,
	}
}

func trimNumeric(value string) string {
	if !strings.Contains(value, ".") {
		return value
	}
	return strings.TrimSuffix(strings.TrimRight(value, "0"), ".")
}

func numericText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	default:
		return fmt.Sprint(typed)
	}
}
