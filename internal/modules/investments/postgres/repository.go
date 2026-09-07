package postgres

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/suljis/fin/internal/modules/investments"
	"github.com/suljis/fin/internal/pagination"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) queries(ctx context.Context) *Queries {
	return New(transactionpostgres.Resolve(ctx, r.db))
}

func (r *Repository) Create(ctx context.Context, position investments.Position, payments []investments.Payment, movement *investments.LedgerMovement) error {
	if err := r.queries(ctx).CreatePosition(ctx, positionParams(position)); err != nil {
		return fmt.Errorf("create investment position: %w", err)
	}
	for _, payment := range payments {
		if err := r.createPayment(ctx, payment); err != nil {
			return err
		}
	}
	if movement != nil {
		return r.createMovement(ctx, *movement)
	}
	return nil
}

func (r *Repository) GetForUpdate(ctx context.Context, userID, id uuid.UUID) (investments.Position, error) {
	row, err := r.queries(ctx).GetPositionForUpdate(ctx, GetPositionForUpdateParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return investments.Position{}, investments.ErrNotFound
	}
	if err != nil {
		return investments.Position{}, fmt.Errorf("get investment position: %w", err)
	}
	return positionFromValues(row.ID, row.UserID, row.Type, row.Status, row.Name, row.CurrencyCode, row.Symbol, row.OpenedOn, row.MaturityOn, row.PrincipalCents, row.FaceValueCents, row.Quantity, row.AnnualRate, row.PaymentFrequencyMonths, row.CapitalizesInterest, row.Ticker, row.MicCode, row.AcquisitionValueCents, row.FundingAccountID, row.ArchivedAt, row.CreatedAt, row.UpdatedAt), nil
}

func (r *Repository) Update(ctx context.Context, position investments.Position) error {
	params := updatePositionParams(position)
	affected, err := r.queries(ctx).UpdatePosition(ctx, params)
	if err != nil {
		return fmt.Errorf("update investment position: %w", err)
	}
	if affected == 0 {
		return investments.ErrNotFound
	}
	return nil
}

func (r *Repository) ReplaceFundingMovement(ctx context.Context, userID, positionID uuid.UUID, now time.Time, movement *investments.LedgerMovement) error {
	if err := r.queries(ctx).DeleteFundingMovements(ctx, DeleteFundingMovementsParams{DeletedAt: pgTime(now), UserID: pgUUID(userID), PositionID: pgUUID(positionID)}); err != nil {
		return fmt.Errorf("replace investment funding movement: %w", err)
	}
	if movement != nil {
		return r.createMovement(ctx, *movement)
	}
	return nil
}

func (r *Repository) Archive(ctx context.Context, userID, id uuid.UUID, now time.Time) error {
	affected, err := r.queries(ctx).ArchivePosition(ctx, ArchivePositionParams{ArchivedAt: pgTime(now), ID: pgUUID(id), UserID: pgUUID(userID)})
	if err != nil {
		return fmt.Errorf("archive investment position: %w", err)
	}
	if affected == 0 {
		return investments.ErrNotFound
	}
	return nil
}

func (r *Repository) ReplaceFutureGeneratedPayments(ctx context.Context, userID, positionID uuid.UUID, now time.Time, payments []investments.Payment) error {
	if err := r.queries(ctx).DeleteFutureGeneratedPayments(ctx, DeleteFutureGeneratedPaymentsParams{UserID: pgUUID(userID), PositionID: pgUUID(positionID), Today: pgDate(now)}); err != nil {
		return fmt.Errorf("replace investment schedule: %w", err)
	}
	for _, payment := range payments {
		if payment.DueOn.Before(day(now)) {
			continue
		}
		if err := r.createPayment(ctx, payment); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) AddPayment(ctx context.Context, payment investments.Payment) error {
	return r.createPayment(ctx, payment)
}

func (r *Repository) createPayment(ctx context.Context, payment investments.Payment) error {
	err := r.queries(ctx).CreatePayment(ctx, CreatePaymentParams{ID: pgUUID(payment.ID), UserID: pgUUID(payment.UserID), PositionID: pgUUID(payment.PositionID), Kind: InvestmentPaymentKind(payment.Kind), DueOn: pgDate(payment.DueOn), ExpectedCents: payment.ExpectedCents, Source: InvestmentPaymentSource(payment.Source), Edited: payment.Edited, ReceivedAt: optionalTime(payment.ReceivedAt), ReceivedCents: optionalInt(payment.ReceivedCents), ReceivingAccountID: optionalUUID(payment.ReceivingAccountID), LedgerTransactionID: optionalUUID(payment.LedgerTransactionID), CreatedAt: pgTime(payment.CreatedAt), UpdatedAt: pgTime(payment.UpdatedAt)})
	if err != nil {
		return fmt.Errorf("create investment payment: %w", err)
	}
	return nil
}

func (r *Repository) GetPaymentForUpdate(ctx context.Context, userID, id uuid.UUID) (investments.Payment, error) {
	row, err := r.queries(ctx).GetPaymentForUpdate(ctx, GetPaymentForUpdateParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return investments.Payment{}, investments.ErrPaymentNotFound
	}
	if err != nil {
		return investments.Payment{}, fmt.Errorf("get investment payment: %w", err)
	}
	return paymentFromModel(row), nil
}

func (r *Repository) UpdatePayment(ctx context.Context, payment investments.Payment, movement *investments.LedgerMovement) error {
	if movement != nil {
		if err := r.createMovement(ctx, *movement); err != nil {
			return err
		}
	}
	affected, err := r.queries(ctx).UpdatePayment(ctx, UpdatePaymentParams{ReceivedAt: optionalTime(payment.ReceivedAt), ReceivedCents: optionalInt(payment.ReceivedCents), ReceivingAccountID: optionalUUID(payment.ReceivingAccountID), LedgerTransactionID: optionalUUID(payment.LedgerTransactionID), UpdatedAt: pgTime(payment.UpdatedAt), ID: pgUUID(payment.ID), UserID: pgUUID(payment.UserID)})
	if err != nil {
		return fmt.Errorf("receive investment payment: %w", err)
	}
	if affected == 0 {
		return investments.ErrPaymentNotFound
	}
	return nil
}

func (r *Repository) UpdatePaymentTerms(ctx context.Context, payment investments.Payment) error {
	affected, err := r.queries(ctx).UpdatePaymentTerms(ctx, UpdatePaymentTermsParams{Kind: InvestmentPaymentKind(payment.Kind), DueOn: pgDate(payment.DueOn), ExpectedCents: payment.ExpectedCents, UpdatedAt: pgTime(payment.UpdatedAt), ID: pgUUID(payment.ID), UserID: pgUUID(payment.UserID)})
	if err != nil {
		return fmt.Errorf("edit investment payment: %w", err)
	}
	if affected == 0 {
		return investments.ErrPaymentNotFound
	}
	return nil
}

func (r *Repository) ReversePayment(ctx context.Context, payment investments.Payment, now time.Time) error {
	if payment.LedgerTransactionID != uuid.Nil {
		if err := r.queries(ctx).DeletePaymentMovement(ctx, DeletePaymentMovementParams{DeletedAt: pgTime(now), ID: pgUUID(payment.LedgerTransactionID), UserID: pgUUID(payment.UserID), PaymentID: pgUUID(payment.ID)}); err != nil {
			return fmt.Errorf("reverse investment ledger movement: %w", err)
		}
	}
	affected, err := r.queries(ctx).ReversePaymentReceipt(ctx, ReversePaymentReceiptParams{UpdatedAt: pgTime(now), ID: pgUUID(payment.ID), UserID: pgUUID(payment.UserID)})
	if err != nil {
		return fmt.Errorf("reverse investment payment: %w", err)
	}
	if affected == 0 {
		return investments.ErrPaymentNotFound
	}
	return nil
}

func (r *Repository) createMovement(ctx context.Context, movement investments.LedgerMovement) error {
	err := r.queries(ctx).CreateInvestmentMovement(ctx, CreateInvestmentMovementParams{ID: pgUUID(movement.ID), UserID: pgUUID(movement.UserID), AccountID: pgUUID(movement.AccountID), Role: NullInvestmentMovementRole{InvestmentMovementRole: InvestmentMovementRole(movement.Role), Valid: true}, AmountCents: movement.AmountCents, OccurredAt: pgTime(movement.OccurredAt), Description: pgText(movement.Description), CreatedAt: pgTime(movement.OccurredAt), PositionID: pgUUID(movement.PositionID), PaymentID: optionalUUID(movement.PaymentID)})
	if err != nil {
		return fmt.Errorf("create investment ledger movement: %w", err)
	}
	return nil
}

func (r *Repository) AddQuote(ctx context.Context, quote investments.Quote) error {
	err := r.queries(ctx).CreateQuote(ctx, CreateQuoteParams{ID: pgUUID(quote.ID), UserID: pgUUID(quote.UserID), PositionID: pgUUID(quote.PositionID), PriceCents: quote.PriceCents, ValuedOn: pgDate(quote.ValuedOn), Source: quote.Source, Manual: quote.Manual, CreatedAt: pgTime(quote.CreatedAt)})
	if err != nil {
		return fmt.Errorf("create investment quote: %w", err)
	}
	return nil
}

func (r *Repository) List(ctx context.Context, userID uuid.UUID, asOf time.Time, page pagination.Page) (pagination.Result[investments.PositionView], error) {
	rows, err := r.queries(ctx).ListPositions(ctx, ListPositionsParams{AsOf: pgDate(asOf), UserID: pgUUID(userID), PageOffset: int32(page.Offset()), PageSize: int32(page.Size)})
	if err != nil {
		return pagination.Result[investments.PositionView]{}, fmt.Errorf("list investment positions: %w", err)
	}
	items := make([]investments.PositionView, len(rows))
	for index, row := range rows {
		items[index].Position = positionFromValues(row.ID, row.UserID, row.Type, row.Status, row.Name, row.CurrencyCode, row.Symbol, row.OpenedOn, row.MaturityOn, row.PrincipalCents, row.FaceValueCents, row.Quantity, row.AnnualRate, row.PaymentFrequencyMonths, row.CapitalizesInterest, row.Ticker, row.MicCode, row.AcquisitionValueCents, row.FundingAccountID, row.ArchivedAt, row.CreatedAt, row.UpdatedAt)
		items[index].Quote = quoteFromNullable(userID, items[index].ID, row.QuoteID, row.QuotePriceCents, row.QuoteValuedOn, row.QuoteSource, row.QuoteManual, row.QuoteCreatedAt)
		items[index].CapitalizedCents = row.CapitalizedCents
		items[index].AccrualFrom = datePtr(row.AccrualFrom)
		if row.NextPaymentID.Valid {
			p := investments.Payment{ID: uuid.UUID(row.NextPaymentID.Bytes), UserID: userID, PositionID: items[index].ID, Kind: investments.PaymentKind(row.NextPaymentKind), DueOn: row.NextPaymentDueOn.Time, ExpectedCents: row.NextPaymentExpectedCents}
			items[index].NextPayment = &p
		}
	}
	total := 0
	if len(rows) > 0 {
		total = int(rows[0].Total)
	}
	return pagination.Result[investments.PositionView]{Items: items, Total: total, Page: page}, nil
}

func (r *Repository) GetView(ctx context.Context, userID, id uuid.UUID) (investments.PositionView, error) {
	row, err := r.queries(ctx).GetPositionView(ctx, GetPositionViewParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return investments.PositionView{}, investments.ErrNotFound
	}
	if err != nil {
		return investments.PositionView{}, fmt.Errorf("get investment view: %w", err)
	}
	view := investments.PositionView{Position: positionFromValues(row.ID, row.UserID, row.Type, row.Status, row.Name, row.CurrencyCode, row.Symbol, row.OpenedOn, row.MaturityOn, row.PrincipalCents, row.FaceValueCents, row.Quantity, row.AnnualRate, row.PaymentFrequencyMonths, row.CapitalizesInterest, row.Ticker, row.MicCode, row.AcquisitionValueCents, row.FundingAccountID, row.ArchivedAt, row.CreatedAt, row.UpdatedAt)}
	view.Quote = quoteFromNullable(userID, id, row.QuoteID, row.QuotePriceCents, row.QuoteValuedOn, row.QuoteSource, row.QuoteManual, row.QuoteCreatedAt)
	rows, err := r.queries(ctx).ListPositionPayments(ctx, ListPositionPaymentsParams{PositionID: pgUUID(id), UserID: pgUUID(userID)})
	if err != nil {
		return investments.PositionView{}, fmt.Errorf("list investment schedule: %w", err)
	}
	view.Payments = make([]investments.Payment, len(rows))
	for index, payment := range rows {
		view.Payments[index] = paymentFromModel(payment)
	}
	return view, nil
}

func (r *Repository) Upcoming(ctx context.Context, userID uuid.UUID, asOf time.Time, limit int) ([]investments.PaymentView, error) {
	rows, err := r.queries(ctx).ListUpcomingPayments(ctx, ListUpcomingPaymentsParams{AsOf: pgDate(asOf), UserID: pgUUID(userID), ItemLimit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("list upcoming investment payments: %w", err)
	}
	items := make([]investments.PaymentView, len(rows))
	today := day(asOf)
	for index, row := range rows {
		items[index] = investments.PaymentView{Payment: investments.Payment{ID: uuid.UUID(row.ID.Bytes), UserID: userID, PositionID: uuid.UUID(row.PositionID.Bytes), PositionName: row.PositionName, Kind: investments.PaymentKind(row.Kind), DueOn: row.DueOn.Time, ExpectedCents: row.ExpectedCents, Source: string(row.Source), Edited: row.Edited, ReceivedAt: timePtr(row.ReceivedAt), ReceivedCents: row.ReceivedCents.Int64, ReceivingAccountID: uuidValue(row.ReceivingAccountID), LedgerTransactionID: uuidValue(row.LedgerTransactionID), CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time}, CurrencyCode: row.CurrencyCode, CurrencySymbol: row.CurrencySymbol, Overdue: row.DueOn.Time.Before(today)}
	}
	return items, nil
}

func (r *Repository) Currencies(ctx context.Context, userID uuid.UUID, asOf time.Time) ([]investments.CurrencySummary, error) {
	rows, err := r.queries(ctx).ListCurrencyValuationInputs(ctx, ListCurrencyValuationInputsParams{AsOf: pgDate(asOf), UserID: pgUUID(userID)})
	if err != nil {
		return nil, fmt.Errorf("summarize investments: %w", err)
	}
	byCode := make(map[string]*investments.CurrencySummary)
	order := make([]string, 0)
	for _, row := range rows {
		summary := byCode[row.Code]
		if summary == nil {
			summary = &investments.CurrencySummary{Code: row.Code, Name: row.Name, Symbol: row.Symbol}
			byCode[row.Code] = summary
			order = append(order, row.Code)
		}
		summary.PositionCount++
		if investments.Type(row.Type) == investments.ETF {
			if !row.QuoteValuedOn.Valid {
				summary.UnpricedCount++
				continue
			}
			value, valueErr := investments.ETFValue(textValue(row.Quantity), row.QuotePriceCents)
			if valueErr == nil {
				summary.ValueCents += value
			}
			continue
		}
		base := row.PrincipalCents.Int64
		if investments.Type(row.Type) == investments.OVDP {
			quantity, _, parseErr := investments.ParseDecimal(textValue(row.Quantity))
			if parseErr != nil {
				continue
			}
			base, _ = multiply(baseValue(row.FaceValueCents), quantity)
		}
		base += row.CapitalizedCents
		from := row.OpenedOn.Time
		if row.AccrualFrom.Valid {
			from = row.AccrualFrom.Time
		}
		to := asOf
		if row.MaturityOn.Valid && to.After(row.MaturityOn.Time) {
			to = row.MaturityOn.Time
		}
		accrued, _ := investments.AccruedInterest(base, textValue(row.AnnualRate), from, to)
		summary.ValueCents += base + accrued
	}
	result := make([]investments.CurrencySummary, 0, len(order))
	for _, code := range order {
		result = append(result, *byCode[code])
	}
	return result, nil
}

func positionParams(p investments.Position) CreatePositionParams {
	return CreatePositionParams{ID: pgUUID(p.ID), UserID: pgUUID(p.UserID), Type: InvestmentType(p.Type), Status: InvestmentStatus(p.Status), Name: p.Name, OpenedOn: pgDate(p.OpenedOn), MaturityOn: optionalDate(p.MaturityOn), PrincipalCents: optionalInt(p.PrincipalCents), FaceValueCents: optionalInt(p.FaceValueCents), Quantity: numeric(p.Quantity), AnnualRate: numeric(p.AnnualRate), PaymentFrequencyMonths: optionalInt4(p.PaymentFrequencyMonths), CapitalizesInterest: p.CapitalizesInterest, Ticker: pgText(p.Ticker), MicCode: pgText(p.MICCode), AcquisitionValueCents: optionalInt(p.AcquisitionValueCents), FundingAccountID: optionalUUID(p.FundingAccountID), CreatedAt: pgTime(p.CreatedAt), UpdatedAt: pgTime(p.UpdatedAt), CurrencyCode: p.CurrencyCode}
}

func updatePositionParams(p investments.Position) UpdatePositionParams {
	base := positionParams(p)
	return UpdatePositionParams{Type: base.Type, Status: base.Status, Name: base.Name, OpenedOn: base.OpenedOn, MaturityOn: base.MaturityOn, PrincipalCents: base.PrincipalCents, FaceValueCents: base.FaceValueCents, Quantity: base.Quantity, AnnualRate: base.AnnualRate, PaymentFrequencyMonths: base.PaymentFrequencyMonths, CapitalizesInterest: base.CapitalizesInterest, Ticker: base.Ticker, MicCode: base.MicCode, AcquisitionValueCents: base.AcquisitionValueCents, FundingAccountID: base.FundingAccountID, UpdatedAt: base.UpdatedAt, ID: base.ID, UserID: base.UserID, CurrencyCode: base.CurrencyCode}
}

func positionFromValues(id, userID pgtype.UUID, typ InvestmentType, status InvestmentStatus, name, code, symbol string, opened, maturity pgtype.Date, principal, face pgtype.Int8, quantity, rate any, frequency pgtype.Int4, capitalizes bool, ticker, mic pgtype.Text, acquisition pgtype.Int8, funding pgtype.UUID, archived, created, updated pgtype.Timestamptz) investments.Position {
	return investments.Position{ID: uuid.UUID(id.Bytes), UserID: uuid.UUID(userID.Bytes), Type: investments.Type(typ), Status: investments.Status(status), Name: name, CurrencyCode: code, Symbol: symbol, OpenedOn: opened.Time, MaturityOn: datePtr(maturity), PrincipalCents: principal.Int64, FaceValueCents: face.Int64, Quantity: textValue(quantity), AnnualRate: textValue(rate), PaymentFrequencyMonths: int(frequency.Int32), CapitalizesInterest: capitalizes, Ticker: ticker.String, MICCode: mic.String, AcquisitionValueCents: acquisition.Int64, FundingAccountID: uuidValue(funding), ArchivedAt: timePtr(archived), CreatedAt: created.Time, UpdatedAt: updated.Time}
}

func paymentFromModel(p InvestmentPayment) investments.Payment {
	return investments.Payment{ID: uuid.UUID(p.ID.Bytes), UserID: uuid.UUID(p.UserID.Bytes), PositionID: uuid.UUID(p.PositionID.Bytes), Kind: investments.PaymentKind(p.Kind), DueOn: p.DueOn.Time, ExpectedCents: p.ExpectedCents, Source: string(p.Source), Edited: p.Edited, ReceivedAt: timePtr(p.ReceivedAt), ReceivedCents: p.ReceivedCents.Int64, ReceivingAccountID: uuidValue(p.ReceivingAccountID), LedgerTransactionID: uuidValue(p.LedgerTransactionID), CreatedAt: p.CreatedAt.Time, UpdatedAt: p.UpdatedAt.Time}
}

func quoteFromNullable(userID, positionID uuid.UUID, id pgtype.UUID, price int64, valued pgtype.Date, source string, manual bool, created pgtype.Timestamptz) *investments.Quote {
	if !id.Valid {
		return nil
	}
	return &investments.Quote{ID: uuid.UUID(id.Bytes), UserID: userID, PositionID: positionID, PriceCents: price, ValuedOn: valued.Time, Source: source, Manual: manual, CreatedAt: created.Time}
}

func pgUUID(value uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: value, Valid: true} }
func optionalUUID(value uuid.UUID) pgtype.UUID {
	if value == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgUUID(value)
}

func uuidValue(value pgtype.UUID) uuid.UUID {
	if !value.Valid {
		return uuid.Nil
	}
	return uuid.UUID(value.Bytes)
}
func pgTime(value time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: value, Valid: true} }
func optionalTime(value *time.Time) pgtype.Timestamptz {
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
func pgDate(value time.Time) pgtype.Date { return pgtype.Date{Time: day(value), Valid: true} }
func optionalDate(value *time.Time) pgtype.Date {
	if value == nil {
		return pgtype.Date{}
	}
	return pgDate(*value)
}

func datePtr(value pgtype.Date) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time
	return &result
}

func day(value time.Time) time.Time {
	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}
func pgText(value string) pgtype.Text     { return pgtype.Text{String: value, Valid: value != ""} }
func optionalInt(value int64) pgtype.Int8 { return pgtype.Int8{Int64: value, Valid: value != 0} }
func optionalInt4(value int) pgtype.Int4  { return pgtype.Int4{Int32: int32(value), Valid: value != 0} }
func numeric(value string) pgtype.Numeric {
	if value == "" {
		return pgtype.Numeric{}
	}
	var result pgtype.Numeric
	_ = result.Scan(value)
	return result
}

func textValue(value any) string {
	var result string
	switch v := value.(type) {
	case string:
		result = v
	case []byte:
		result = string(v)
	default:
		result = fmt.Sprint(v)
	}
	if strings.Contains(result, ".") {
		result = strings.TrimRight(strings.TrimRight(result, "0"), ".")
	}
	return result
}

func multiply(cents int64, factor interface {
	Num() *big.Int
	Denom() *big.Int
},
) (int64, error) {
	rat := new(big.Rat).SetFrac(factor.Num(), factor.Denom())
	value := new(big.Rat).Mul(new(big.Rat).SetInt64(cents), rat)
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(value.Num(), value.Denom(), remainder)
	if new(big.Int).Lsh(remainder, 1).Cmp(value.Denom()) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsInt64() {
		return 0, investments.ErrInvalidInput
	}
	return quotient.Int64(), nil
}
func baseValue(value pgtype.Int8) int64 { return value.Int64 }
