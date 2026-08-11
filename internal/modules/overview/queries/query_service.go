package queries

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	accountqueries "github.com/suljis/fin/internal/modules/accounts/queries"
	"github.com/suljis/fin/internal/modules/overview"
	transactionqueries "github.com/suljis/fin/internal/modules/transactions/queries"
	"github.com/suljis/fin/internal/pagination"
)

const (
	recentTransactionLimit = 5
	positionAccountLimit   = 4
)

type AccountQueries interface {
	Position(context.Context, uuid.UUID) ([]accountqueries.CurrencyPosition, error)
	PositionReport(context.Context, uuid.UUID, string, time.Time, time.Time, int) (accountqueries.PositionReport, error)
}

type TransactionQueries interface {
	List(context.Context, uuid.UUID, transactionqueries.Filter, pagination.Page) (pagination.Result[transactionqueries.View], error)
}

type Service struct {
	accounts     AccountQueries
	transactions TransactionQueries
	clock        clock.Source
}

type queryResult[T any] struct {
	value T
	err   error
}

func NewService(accounts AccountQueries, transactions TransactionQueries, clock clock.Source) *Service {
	return &Service{accounts: accounts, transactions: transactions, clock: clock}
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID, requestedCurrency string) (overview.Projection, error) {
	asOf := s.clock.Now().UTC()
	recentResult := make(chan queryResult[pagination.Result[transactionqueries.View]], 1)
	go func() {
		value, err := s.transactions.List(
			ctx, userID, transactionqueries.Filter{To: &asOf}, pagination.New(1, recentTransactionLimit),
		)
		recentResult <- queryResult[pagination.Result[transactionqueries.View]]{value: value, err: err}
	}()

	positions, err := s.accounts.Position(ctx, userID)
	if err != nil {
		return overview.Projection{}, fmt.Errorf("list position currencies: %w", err)
	}
	projection := overview.Projection{Currencies: currencies(positions)}
	selected, ok := selectCurrency(projection.Currencies, requestedCurrency)
	if ok {
		projection.Currency = selected
		day := utcDay(asOf)
		historyFrom := day.AddDate(-1, 0, 0)
		report, reportErr := s.accounts.PositionReport(
			ctx, userID, selected.Code, historyFrom, asOf, positionAccountLimit,
		)
		if reportErr != nil {
			return overview.Projection{}, fmt.Errorf("load position report: %w", reportErr)
		}
		projection.Accounts = accounts(report.Accounts)
		projection.Periods = periods(report.History, day, asOf)
		if len(report.History) > 0 {
			projection.CurrentBalanceCents = report.History[len(report.History)-1].BalanceCents
		}
	}

	recent := <-recentResult
	if recent.err != nil {
		return overview.Projection{}, fmt.Errorf("list recent transactions: %w", recent.err)
	}
	projection.RecentTransactions = transactions(recent.value.Items)
	return projection, nil
}

func selectCurrency(items []overview.Currency, requested string) (overview.Currency, bool) {
	requested = strings.ToUpper(strings.TrimSpace(requested))
	for _, item := range items {
		if item.Code == requested {
			return item, true
		}
	}
	if len(items) == 0 {
		return overview.Currency{}, false
	}
	return items[0], true
}

func currencies(items []accountqueries.CurrencyPosition) []overview.Currency {
	result := make([]overview.Currency, len(items))
	for i, item := range items {
		result[i] = overview.Currency{Code: item.Code, Name: item.Name, Symbol: item.Symbol}
	}
	return result
}

func accounts(items []accountqueries.AccountPosition) []overview.Account {
	result := make([]overview.Account, len(items))
	for i, item := range items {
		result[i] = overview.Account{ID: item.UUID, Name: item.Name, BalanceCents: item.BalanceCents}
	}
	return result
}

func transactions(items []transactionqueries.View) []overview.Transaction {
	result := make([]overview.Transaction, len(items))
	for i, item := range items {
		result[i] = overview.Transaction{
			ID: item.ID, AccountID: item.AccountID, Type: string(item.Type), AmountCents: item.AmountCents,
			OccurredAt: item.OccurredAt, Description: item.Description, CategoryName: item.CategoryName,
			AccountName: item.AccountName, CurrencyCode: item.CurrencyCode,
			CurrencyName: item.CurrencyName, CurrencySymbol: item.CurrencySymbol,
		}
	}
	return result
}

func periods(history []accountqueries.PositionPoint, day, asOf time.Time) []overview.Period {
	definitions := []struct {
		key, label string
		from       time.Time
	}{
		{key: "1m", label: "1M", from: day.AddDate(0, -1, 0)},
		{key: "3m", label: "3M", from: day.AddDate(0, -3, 0)},
		{key: "6m", label: "6M", from: day.AddDate(0, -6, 0)},
		{key: "ytd", label: "YTD", from: time.Date(day.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)},
		{key: "1y", label: "1Y", from: day.AddDate(-1, 0, 0)},
	}
	result := make([]overview.Period, 0, len(definitions))
	for _, definition := range definitions {
		points := make([]overview.PositionPoint, 0, len(history))
		for _, point := range history {
			if point.At.Before(definition.from) {
				continue
			}
			points = append(points, overview.PositionPoint{At: point.At, BalanceCents: point.BalanceCents})
		}
		period := overview.Period{Key: definition.key, Label: definition.label, From: definition.from, To: asOf, Points: points}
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
