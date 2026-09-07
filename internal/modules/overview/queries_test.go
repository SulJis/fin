package overview_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/investments"
	"github.com/suljis/fin/internal/modules/overview"
	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/pagination"
)

type accountQueriesFake struct {
	positions      []accounts.CurrencyPosition
	report         accounts.PositionReport
	positionErr    error
	reportErr      error
	requestedCode  string
	requestedFrom  time.Time
	requestedAsOf  time.Time
	requestedLimit int
}

func (f *accountQueriesFake) Position(
	context.Context,
	uuid.UUID,
) ([]accounts.CurrencyPosition, error) {
	return f.positions, f.positionErr
}

func (f *accountQueriesFake) PositionReport(
	_ context.Context,
	_ uuid.UUID,
	code string,
	from, asOf time.Time,
	limit int,
) (accounts.PositionReport, error) {
	f.requestedCode, f.requestedFrom, f.requestedAsOf, f.requestedLimit = code, from, asOf, limit
	return f.report, f.reportErr
}

type transactionQueriesFake struct {
	result pagination.Result[transactions.View]
	err    error
	filter transactions.Filter
	page   pagination.Page
}

type ledgerTransactionQueriesFake struct {
	transactionQueriesFake
	ledger pagination.Result[transactions.LedgerEvent]
}

type investmentQueriesFake struct {
	summaries []investments.CurrencySummary
	err       error
}

func (f *investmentQueriesFake) Summary(context.Context, uuid.UUID) ([]investments.CurrencySummary, error) {
	return f.summaries, f.err
}

func TestOverviewAddsInvestmentsToNetWorth(t *testing.T) {
	now := time.Date(2026, time.August, 12, 12, 0, 0, 0, time.UTC)
	accountFake := &accountQueriesFake{
		positions: []accounts.CurrencyPosition{{Code: "EUR", Name: "Euro", Symbol: "€"}},
		report:    accounts.PositionReport{History: []accounts.PositionPoint{{At: now, BalanceCents: 125_000}}},
	}
	investmentFake := &investmentQueriesFake{summaries: []investments.CurrencySummary{
		{Code: "EUR", Name: "Euro", Symbol: "€", ValueCents: 275_000, PositionCount: 2, UnpricedCount: 1},
	}}

	projection, err := overview.NewQueries(
		accountFake,
		&transactionQueriesFake{},
		clock.SourceFunc(func() time.Time { return now }),
		investmentFake,
	).Get(context.Background(), uuid.New(), "EUR")
	if err != nil {
		t.Fatal(err)
	}
	if projection.CashBalanceCents != 125_000 || projection.InvestmentValueCents != 275_000 ||
		projection.CurrentBalanceCents != 400_000 || projection.UnpricedInvestmentCount != 1 {
		t.Fatalf("unexpected net worth projection: %+v", projection)
	}
}

func (f *ledgerTransactionQueriesFake) ListLedger(
	_ context.Context,
	_ uuid.UUID,
	filter transactions.Filter,
	page pagination.Page,
) (pagination.Result[transactions.LedgerEvent], error) {
	f.filter, f.page = filter, page
	return f.ledger, f.err
}

func (f *transactionQueriesFake) List(
	_ context.Context,
	_ uuid.UUID,
	filter transactions.Filter,
	page pagination.Page,
) (pagination.Result[transactions.View], error) {
	f.filter, f.page = filter, page
	return f.result, f.err
}

func TestOverviewProjectionChoosesCurrencyAndBuildsEveryPeriod(t *testing.T) {
	now := time.Date(2026, time.August, 11, 12, 30, 0, 0, time.UTC)
	accountID, transactionID := uuid.New(), uuid.New()
	accountFake := &accountQueriesFake{
		positions: []accounts.CurrencyPosition{
			{Code: "EUR", Name: "Euro", Symbol: "€"},
			{Code: "USD", Name: "US Dollar", Symbol: "$"},
		},
		report: accounts.PositionReport{
			Accounts: []accounts.AccountPosition{
				{UUID: accountID, Name: "Household reserve", BalanceCents: 650},
			},
			History: []accounts.PositionPoint{
				{At: time.Date(2025, time.August, 11, 0, 0, 0, 0, time.UTC), BalanceCents: 100},
				{At: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC), BalanceCents: 200},
				{At: time.Date(2026, time.February, 11, 0, 0, 0, 0, time.UTC), BalanceCents: 300},
				{At: time.Date(2026, time.May, 11, 0, 0, 0, 0, time.UTC), BalanceCents: 400},
				{At: time.Date(2026, time.July, 11, 0, 0, 0, 0, time.UTC), BalanceCents: 500},
				{At: now, BalanceCents: 650},
			},
		},
	}
	transactionFake := &transactionQueriesFake{
		result: pagination.Result[transactions.View]{Items: []transactions.View{
			{
				Transaction: transactions.Transaction{
					ID:          transactionID,
					AccountID:   accountID,
					Type:        transactions.Income,
					AmountCents: 150,
					OccurredAt:  now.Add(-time.Hour),
				},
				AccountName:    "Household reserve",
				CategoryName:   "Interest",
				CurrencyCode:   "EUR",
				CurrencySymbol: "€",
			},
		}},
	}

	systemClock := clock.SourceFunc(func() time.Time { return now })
	projection, err := overview.NewQueries(accountFake, transactionFake, systemClock).
		Get(
			context.Background(), uuid.New(), "not-a-currency",
		)
	if err != nil {
		t.Fatal(err)
	}
	if projection.Currency.Code != "EUR" || projection.CurrentBalanceCents != 650 ||
		accountFake.requestedCode != "EUR" {
		t.Fatalf("unexpected selected position: %+v", projection)
	}
	if accountFake.requestedFrom != time.Date(2025, time.August, 11, 0, 0, 0, 0, time.UTC) ||
		accountFake.requestedAsOf != now || accountFake.requestedLimit != 4 {
		t.Fatalf(
			"unexpected report request: %s %s %d",
			accountFake.requestedFrom,
			accountFake.requestedAsOf,
			accountFake.requestedLimit,
		)
	}
	wantChanges := map[string]int64{"1m": 150, "3m": 250, "6m": 350, "ytd": 450, "1y": 550}
	if len(projection.Periods) != len(wantChanges) {
		t.Fatalf("unexpected periods: %+v", projection.Periods)
	}
	for _, period := range projection.Periods {
		if period.ChangeCents != wantChanges[period.Key] {
			t.Fatalf("unexpected %s change: %d", period.Key, period.ChangeCents)
		}
	}
	if transactionFake.page != pagination.New(1, 5) || transactionFake.filter.To == nil ||
		*transactionFake.filter.To != now {
		t.Fatalf(
			"unexpected recent transaction query: %+v %+v",
			transactionFake.page,
			transactionFake.filter,
		)
	}
	if len(projection.RecentTransactions) != 1 ||
		projection.RecentTransactions[0].ID != transactionID {
		t.Fatalf("unexpected recent transactions: %+v", projection.RecentTransactions)
	}
}

func TestOverviewProjectionHonorsRequestedCurrency(t *testing.T) {
	now := time.Date(2026, time.August, 11, 12, 30, 0, 0, time.UTC)
	accountFake := &accountQueriesFake{
		positions: []accounts.CurrencyPosition{
			{Code: "EUR", Name: "Euro", Symbol: "€"},
			{Code: "USD", Name: "US Dollar", Symbol: "$"},
		},
		report: accounts.PositionReport{
			History: []accounts.PositionPoint{{At: now, BalanceCents: 12500}},
		},
	}

	systemClock := clock.SourceFunc(func() time.Time { return now })
	projection, err := overview.NewQueries(accountFake, &transactionQueriesFake{}, systemClock).
		Get(
			context.Background(), uuid.New(), "usd",
		)
	if err != nil {
		t.Fatal(err)
	}
	if projection.Currency.Code != "USD" || projection.Currency.Symbol != "$" ||
		accountFake.requestedCode != "USD" {
		t.Fatalf(
			"requested currency was not used: projection=%+v reportCurrency=%q",
			projection.Currency,
			accountFake.requestedCode,
		)
	}
}

func TestOverviewProjectionMapsTransferAsOneRecentActivity(t *testing.T) {
	now := time.Date(2026, time.August, 11, 12, 30, 0, 0, time.UTC)
	transferID, sourceID, destinationID := uuid.New(), uuid.New(), uuid.New()
	transactionFake := &ledgerTransactionQueriesFake{ledger: pagination.Result[transactions.LedgerEvent]{
		Items: []transactions.LedgerEvent{{
			Kind: transactions.ActivityTransfer,
			Transfer: &transactions.TransferView{
				Transfer: transactions.Transfer{
					ID: transferID, OccurredAt: now,
					Source:       transactions.Transaction{AccountID: sourceID, AmountCents: 10000},
					Destination:  transactions.Transaction{AccountID: destinationID, AmountCents: 9235},
					ExchangeRate: "0.9235",
				},
				SourceAccountName: "Daily cash", SourceCurrencyCode: "USD", SourceCurrencySymbol: "$",
				DestinationAccountName: "Euro reserve", DestinationCurrencyCode: "EUR", DestinationCurrencySymbol: "€",
			},
		}},
	}}
	projection, err := overview.NewQueries(
		&accountQueriesFake{}, transactionFake, clock.SourceFunc(func() time.Time { return now }),
	).Get(context.Background(), uuid.New(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(projection.RecentTransactions) != 1 {
		t.Fatalf("expected one logical activity, got %+v", projection.RecentTransactions)
	}
	item := projection.RecentTransactions[0]
	if item.Kind != "transfer" || item.ID != transferID || item.AccountID != sourceID ||
		item.DestinationAccountID != destinationID || item.AmountCents != 10000 ||
		item.DestinationAmountCents != 9235 || item.ExchangeRate != "0.9235" {
		t.Fatalf("unexpected transfer activity: %+v", item)
	}
}

func TestOverviewProjectionKeepsRecentTransactionsWhenNoPositionCurrencyExists(t *testing.T) {
	now := time.Date(2026, time.August, 11, 12, 30, 0, 0, time.UTC)
	transactionFake := &transactionQueriesFake{
		result: pagination.Result[transactions.View]{Items: []transactions.View{{
			Transaction: transactions.Transaction{ID: uuid.New()},
		}}},
	}
	projection, err := overview.NewQueries(
		&accountQueriesFake{}, transactionFake, clock.SourceFunc(func() time.Time { return now }),
	).Get(context.Background(), uuid.New(), "")
	if err != nil {
		t.Fatal(err)
	}
	if projection.Currency.Code != "" || len(projection.Periods) != 0 ||
		len(projection.RecentTransactions) != 1 {
		t.Fatalf("unexpected empty-position projection: %+v", projection)
	}
}

func TestOverviewProjectionPropagatesDependencyFailures(t *testing.T) {
	dependencyErr := errors.New("dependency unavailable")
	tests := []struct {
		name         string
		accounts     *accountQueriesFake
		transactions *transactionQueriesFake
	}{
		{
			name:         "position currencies",
			accounts:     &accountQueriesFake{positionErr: dependencyErr},
			transactions: &transactionQueriesFake{},
		},
		{
			name: "position report",
			accounts: &accountQueriesFake{
				positions: []accounts.CurrencyPosition{{Code: "EUR"}},
				reportErr: dependencyErr,
			},
			transactions: &transactionQueriesFake{},
		},
		{
			name:         "recent transactions",
			accounts:     &accountQueriesFake{},
			transactions: &transactionQueriesFake{err: dependencyErr},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := overview.NewQueries(test.accounts, test.transactions, clock.SourceFunc(clock.Now)).
				Get(context.Background(), uuid.New(), "")
			if !errors.Is(err, dependencyErr) {
				t.Fatalf("expected dependency error, got %v", err)
			}
		})
	}
}
