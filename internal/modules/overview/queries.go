package overview

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	accounts "github.com/suljis/fin/internal/modules/accounts"
	investments "github.com/suljis/fin/internal/modules/investments"
	transactions "github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/pagination"
)

const (
	recentTransactionLimit = 5
	positionAccountLimit   = 4
)

type AccountQueries interface {
	Position(context.Context, uuid.UUID) ([]accounts.CurrencyPosition, error)
	PositionReport(
		context.Context,
		uuid.UUID,
		string,
		time.Time,
		time.Time,
		int,
	) (accounts.PositionReport, error)
}

type TransactionQueries interface {
	List(
		context.Context,
		uuid.UUID,
		transactions.Filter,
		pagination.Page,
	) (pagination.Result[transactions.View], error)
}

type InvestmentQueries interface {
	Summary(context.Context, uuid.UUID) ([]investments.CurrencySummary, error)
}

type ledgerTransactionQueries interface {
	ListLedger(
		context.Context,
		uuid.UUID,
		transactions.Filter,
		pagination.Page,
	) (pagination.Result[transactions.LedgerEvent], error)
}

type Queries struct {
	accounts     AccountQueries
	transactions TransactionQueries
	investments  InvestmentQueries
	clock        clock.Source
}

type queryResult[T any] struct {
	value T
	err   error
}

func NewQueries(
	accounts AccountQueries,
	transactions TransactionQueries,
	clock clock.Source,
	investmentQueries ...InvestmentQueries,
) *Queries {
	queries := &Queries{accounts: accounts, transactions: transactions, clock: clock}
	if len(investmentQueries) > 0 {
		queries.investments = investmentQueries[0]
	}
	return queries
}

func (s *Queries) Get(
	ctx context.Context,
	userID uuid.UUID,
	requestedCurrency string,
) (Projection, error) {
	asOf := s.clock.Now().UTC()
	recentResult := make(chan queryResult[[]Transaction], 1)
	investmentResult := make(chan queryResult[[]investments.CurrencySummary], 1)
	go func() {
		if s.investments == nil {
			investmentResult <- queryResult[[]investments.CurrencySummary]{}
			return
		}
		value, err := s.investments.Summary(ctx, userID)
		investmentResult <- queryResult[[]investments.CurrencySummary]{value: value, err: err}
	}()
	go func() {
		filter, page := transactions.Filter{To: &asOf}, pagination.New(1, recentTransactionLimit)
		if ledger, ok := s.transactions.(ledgerTransactionQueries); ok {
			value, err := ledger.ListLedger(ctx, userID, filter, page)
			recentResult <- queryResult[[]Transaction]{value: mapLedgerEvents(value.Items), err: err}
			return
		}
		value, err := s.transactions.List(ctx, userID, filter, page)
		recentResult <- queryResult[[]Transaction]{value: mapTransactions(value.Items), err: err}
	}()

	positions, err := s.accounts.Position(ctx, userID)
	if err != nil {
		return Projection{}, fmt.Errorf("list position currencies: %w", err)
	}
	investmentSummaries := <-investmentResult
	if investmentSummaries.err != nil {
		return Projection{}, fmt.Errorf("list investment values: %w", investmentSummaries.err)
	}
	projection := Projection{Currencies: mergedCurrencies(positions, investmentSummaries.value)}
	selected, ok := selectCurrency(projection.Currencies, requestedCurrency)
	if ok {
		projection.Currency = selected
		day := utcDay(asOf)
		historyFrom := day.AddDate(-1, 0, 0)
		report, reportErr := s.accounts.PositionReport(
			ctx, userID, selected.Code, historyFrom, asOf, positionAccountLimit,
		)
		if reportErr != nil {
			return Projection{}, fmt.Errorf("load position report: %w", reportErr)
		}
		projection.Accounts = mapAccounts(report.Accounts)
		projection.Periods = periods(report.History, day, asOf)
		if len(report.History) > 0 {
			projection.CashBalanceCents = report.History[len(report.History)-1].BalanceCents
		}
		for _, summary := range investmentSummaries.value {
			if summary.Code == selected.Code {
				projection.InvestmentValueCents = summary.ValueCents
				projection.UnpricedInvestmentCount = summary.UnpricedCount
				break
			}
		}
		projection.CurrentBalanceCents = projection.CashBalanceCents + projection.InvestmentValueCents
	}

	recent := <-recentResult
	if recent.err != nil {
		return Projection{}, fmt.Errorf("list recent transactions: %w", recent.err)
	}
	projection.RecentTransactions = recent.value
	return projection, nil
}

func mergedCurrencies(accountItems []accounts.CurrencyPosition, investmentItems []investments.CurrencySummary) []Currency {
	result := currencies(accountItems)
	seen := make(map[string]bool, len(result))
	for _, item := range result {
		seen[item.Code] = true
	}
	for _, item := range investmentItems {
		if seen[item.Code] {
			continue
		}
		result = append(result, Currency{Code: item.Code, Name: item.Name, Symbol: item.Symbol})
	}
	slices.SortFunc(result, func(a, b Currency) int { return strings.Compare(a.Code, b.Code) })
	return result
}

func selectCurrency(items []Currency, requested string) (Currency, bool) {
	requested = strings.ToUpper(strings.TrimSpace(requested))
	for _, item := range items {
		if item.Code == requested {
			return item, true
		}
	}
	if len(items) == 0 {
		return Currency{}, false
	}
	return items[0], true
}

func currencies(items []accounts.CurrencyPosition) []Currency {
	result := make([]Currency, len(items))
	for i, item := range items {
		result[i] = Currency{Code: item.Code, Name: item.Name, Symbol: item.Symbol}
	}
	return result
}

func mapAccounts(items []accounts.AccountPosition) []Account {
	result := make([]Account, len(items))
	for i, item := range items {
		result[i] = Account{ID: item.UUID, Name: item.Name, BalanceCents: item.BalanceCents}
	}
	return result
}

func mapTransactions(items []transactions.View) []Transaction {
	result := make([]Transaction, len(items))
	for i, item := range items {
		result[i] = Transaction{
			ID:                   item.ID,
			Kind:                 string(transactions.ActivityTransaction),
			AccountID:            item.AccountID,
			Type:                 string(item.Type),
			AmountCents:          item.AmountCents,
			OccurredAt:           item.OccurredAt,
			Description:          item.Description,
			CategoryName:         item.CategoryName,
			AccountName:          item.AccountName,
			CurrencyCode:         item.CurrencyCode,
			CurrencyName:         item.CurrencyName,
			CurrencySymbol:       item.CurrencySymbol,
			InvestmentPositionID: item.InvestmentPositionID,
			InvestmentRole:       item.InvestmentRole,
		}
	}
	return result
}

func mapLedgerEvents(items []transactions.LedgerEvent) []Transaction {
	result := make([]Transaction, 0, len(items))
	for _, event := range items {
		if event.Transaction != nil {
			item := mapTransactions([]transactions.View{*event.Transaction})[0]
			item.Kind = string(event.Kind)
			result = append(result, item)
			continue
		}
		if event.Transfer == nil {
			continue
		}
		item := event.Transfer
		result = append(result, Transaction{
			ID: item.ID, AccountID: item.Source.AccountID, Kind: string(transactions.ActivityTransfer),
			Type: string(transactions.Expense), AmountCents: item.Source.AmountCents,
			OccurredAt: item.OccurredAt, Description: item.Description, CategoryName: "Transfer",
			AccountName: item.SourceAccountName, CurrencyCode: item.SourceCurrencyCode,
			CurrencySymbol: item.SourceCurrencySymbol, DestinationAccountID: item.Destination.AccountID,
			DestinationAmountCents:    item.Destination.AmountCents,
			DestinationAccountName:    item.DestinationAccountName,
			DestinationCurrencyCode:   item.DestinationCurrencyCode,
			DestinationCurrencySymbol: item.DestinationCurrencySymbol, ExchangeRate: item.ExchangeRate,
		})
	}
	return result
}

func periods(history []accounts.PositionPoint, day, asOf time.Time) []Period {
	definitions := []struct {
		key, label string
		from       time.Time
	}{
		{key: "1m", label: "1M", from: day.AddDate(0, -1, 0)},
		{key: "3m", label: "3M", from: day.AddDate(0, -3, 0)},
		{key: "6m", label: "6M", from: day.AddDate(0, -6, 0)},
		{
			key:   "ytd",
			label: "YTD",
			from:  time.Date(day.Year(), time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{key: "1y", label: "1Y", from: day.AddDate(-1, 0, 0)},
	}
	result := make([]Period, 0, len(definitions))
	for _, definition := range definitions {
		points := make([]PositionPoint, 0, len(history))
		for _, point := range history {
			if point.At.Before(definition.from) {
				continue
			}
			points = append(points, PositionPoint{At: point.At, BalanceCents: point.BalanceCents})
		}
		period := Period{
			Key:    definition.key,
			Label:  definition.label,
			From:   definition.from,
			To:     asOf,
			Points: points,
		}
		if len(points) > 0 {
			period.ChangeCents = points[len(points)-1].BalanceCents - points[0].BalanceCents
		}
		result = append(result, period)
	}
	return result
}

func utcDay(value time.Time) time.Time {
	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}
