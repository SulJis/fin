package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/categories"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/transactions"
	transactionsweb "github.com/suljis/fin/internal/modules/transactions/web"
	"github.com/suljis/fin/internal/pagination"
)

type transactionServiceFake struct {
	created       transactions.Input
	items         []transactions.View
	item          transactions.View
	err           error
	transferInput transactions.TransferInput
	transferItem  transactions.TransferView
	suggestion    transactions.RateSuggestion
	ledgerEvents  []transactions.LedgerEvent
}

func (f *transactionServiceFake) ListLedger(
	context.Context,
	uuid.UUID,
	transactions.Filter,
	pagination.Page,
) (pagination.Result[transactions.LedgerEvent], error) {
	events := f.ledgerEvents
	if events == nil {
		events = make([]transactions.LedgerEvent, len(f.items))
		for i := range f.items {
			item := f.items[i]
			events[i] = transactions.LedgerEvent{
				Kind: transactions.ActivityTransaction, OccurredAt: item.OccurredAt, Transaction: &item,
			}
		}
	}
	return pagination.Result[transactions.LedgerEvent]{
		Items: events, Page: pagination.New(1, 10), Total: len(events),
	}, f.err
}

func (f *transactionServiceFake) CreateTransfer(
	_ context.Context,
	_ uuid.UUID,
	input transactions.TransferInput,
) (uuid.UUID, error) {
	f.transferInput = input
	return uuid.New(), f.err
}

func (f *transactionServiceFake) UpdateTransfer(
	_ context.Context,
	_ uuid.UUID,
	_ uuid.UUID,
	input transactions.TransferInput,
) error {
	f.transferInput = input
	return f.err
}

func (f *transactionServiceFake) DeleteTransfer(context.Context, uuid.UUID, uuid.UUID) error {
	return f.err
}

func (f *transactionServiceFake) GetTransfer(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (transactions.TransferView, error) {
	return f.transferItem, f.err
}

func (f *transactionServiceFake) LatestRate(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	uuid.UUID,
	time.Time,
) (transactions.RateSuggestion, error) {
	if f.suggestion.Rate == "" && f.err == nil {
		return transactions.RateSuggestion{}, transactions.ErrTransferNotFound
	}
	return f.suggestion, f.err
}

func (f *transactionServiceFake) Create(
	_ context.Context,
	_ uuid.UUID,
	input transactions.Input,
) (uuid.UUID, error) {
	f.created = input
	return uuid.New(), f.err
}

func (f *transactionServiceFake) Get(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (transactions.View, error) {
	return f.item, f.err
}

func (f *transactionServiceFake) List(
	context.Context,
	uuid.UUID,
	transactions.Filter,
	pagination.Page,
) (pagination.Result[transactions.View], error) {
	return pagination.Result[transactions.View]{
		Items: f.items,
		Page:  pagination.New(1, 10),
		Total: len(f.items),
	}, f.err
}

func (f *transactionServiceFake) Update(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	transactions.Input,
) error {
	return f.err
}

func (f *transactionServiceFake) Delete(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) error {
	return f.err
}

type accountQueriesFake struct{ accounts []accounts.AccountView }

func (f accountQueriesFake) List(
	context.Context,
	uuid.UUID,
	accounts.Filter,
	pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	return pagination.Result[accounts.AccountView]{
		Items: f.accounts,
		Page:  pagination.New(1, pagination.MaxPageSize),
	}, nil
}

type categoryQueriesFake struct{ categories []categories.Category }

func (f categoryQueriesFake) List(
	_ context.Context,
	_ uuid.UUID,
	_ pagination.Page,
) (pagination.Result[categories.Category], error) {
	return pagination.Result[categories.Category]{
		Items: f.categories,
		Page:  pagination.New(1, pagination.MaxPageSize),
	}, nil
}

func TestNewTransactionFormRendersSafeDefaultsAndSelectors(t *testing.T) {
	accountID := uuid.New()
	categoryID := uuid.New()
	mux := newTransactionsMux(&transactionServiceFake{}, []accounts.AccountView{{
		UUID: accountID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"},
	}}, []categories.Category{{ID: categoryID, Name: "Food", Type: categories.Expense}})

	response := serveTransaction(mux, http.MethodGet, "/transactions/new", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	for _, value := range []string{
		`hx-target="#form-drawer-content"`,
		`hx-swap="innerHTML"`,
		`<select name="account_id"`,
		`value="` + accountID.String() + `"`,
		`<select name="category_id"`,
		`value="` + categoryID.String() + `"`,
		`name="type" value="expense" checked`,
		`data-timezone-offset`,
		`<details class="transaction-details">`,
		`<summary>More details</summary>`,
	} {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("page missing %q: %s", value, response.Body.String())
		}
	}
	if strings.Contains(response.Body.String(), "@accountSelect") {
		t.Fatalf("page contains an unrendered account selector: %s", response.Body.String())
	}
	body := response.Body.String()
	if strings.Index(
		body,
		`<select name="account_id"`,
	) > strings.Index(
		body,
		`<details class="transaction-details">`,
	) ||
		strings.Index(
			body,
			`<select name="category_id"`,
		) > strings.Index(
			body,
			`<details class="transaction-details">`,
		) {
		t.Fatalf("essential selectors should appear before optional details: %s", body)
	}
}

func TestNewTransactionFormPrefillsRequestedAccount(t *testing.T) {
	defaultAccountID := uuid.New()
	requestedAccountID := uuid.New()
	mux := newTransactionsMux(&transactionServiceFake{}, []accounts.AccountView{
		{UUID: defaultAccountID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"}},
		{UUID: requestedAccountID, Name: "Savings", Currency: accounts.CurrencyView{Code: "EUR"}},
	}, []categories.Category{{ID: uuid.New(), Name: "Food", Type: categories.Expense}})

	response := serveTransaction(
		mux,
		http.MethodGet,
		"/transactions/new?account_id="+requestedAccountID.String(),
		"",
	)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	if !strings.Contains(body, `value="`+requestedAccountID.String()+`" selected`) {
		t.Fatalf("requested account is not selected: %s", body)
	}
	if strings.Contains(body, `value="`+defaultAccountID.String()+`" selected`) {
		t.Fatalf("default account remained selected: %s", body)
	}
}

func TestTransactionsPageRendersReadOnlyLedgerTable(t *testing.T) {
	accountID, categoryID, transactionID := uuid.New(), uuid.New(), uuid.New()
	service := &transactionServiceFake{items: []transactions.View{
		{
			Transaction: transactions.Transaction{
				ID:          transactionID,
				AccountID:   accountID,
				CategoryID:  categoryID,
				Type:        transactions.Expense,
				AmountCents: 8246,
				OccurredAt:  time.Date(2026, 7, 13, 9, 30, 0, 0, time.UTC),
				Description: "Market",
			},
			AccountName:       "Cash",
			CategoryName:      "Food",
			CurrencyCode:      "USD",
			CurrencySymbol:    "$",
			BalanceAfterCents: 1754,
		},
	}}
	mux := newTransactionsMux(
		service,
		[]accounts.AccountView{
			{UUID: accountID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"}},
		},
		[]categories.Category{{ID: categoryID, Name: "Food", Type: categories.Expense}},
	)

	response := serveTransaction(mux, http.MethodGet, "/transactions", "")
	body := response.Body.String()
	for _, value := range []string{
		"Inspect and maintain the household ledger", "All records", "Transaction ledger", "1–1 of 1",
		"Market", "Food", "Cash", "−$82.46 USD", "$17.54 USD", ">Date<", ">Mon<", ">13 Jul<", ">2026<",
		`data-transaction-ledger`, `data-transaction-day-group`,
		`data-transaction-occurred="2026-07-13T09:30:00Z"`,
		`class="transaction-date-cell"`, `rowspan="1"`, ">Details</a>",
	} {
		if !strings.Contains(body, value) {
			t.Fatalf("ledger missing %q: %s", value, body)
		}
	}
	if strings.Contains(body, `action="/transactions/`+transactionID.String()+`/update"`) ||
		strings.Contains(body, `value="82.46"`) {
		t.Fatalf("saved row rendered editable controls: %s", body)
	}
	if strings.Contains(body, ">Description<") || strings.Contains(body, "09:30 UTC") ||
		strings.Contains(
			body,
			`class="button--danger-quiet"`,
		) || strings.Contains(body, `action="/transactions/`+transactionID.String()+`/delete"`) {
		t.Fatalf("ledger retained an obsolete time-first table structure: %s", body)
	}
}

func TestTransactionsPageCommunicatesActiveFilters(t *testing.T) {
	mux := newTransactionsMux(&transactionServiceFake{}, nil, nil)

	response := serveTransaction(mux, http.MethodGet, "/transactions?type=expense", "")
	body := response.Body.String()
	for _, value := range []string{"Filtered", `value="expense" selected`, ">Clear</a>"} {
		if !strings.Contains(body, value) {
			t.Fatalf("filtered ledger missing %q: %s", value, body)
		}
	}
}

func TestTransactionsPageOmitsEmptyTransactionComment(t *testing.T) {
	accountID, categoryID := uuid.New(), uuid.New()
	service := &transactionServiceFake{items: []transactions.View{
		{
			Transaction: transactions.Transaction{
				ID:          uuid.New(),
				AccountID:   accountID,
				CategoryID:  categoryID,
				Type:        transactions.Income,
				AmountCents: 1000,
				OccurredAt:  time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC),
			},
			AccountName:       "Cash",
			CategoryName:      "Salary",
			CurrencyCode:      "USD",
			CurrencySymbol:    "$",
			BalanceAfterCents: 1000,
		},
	}}
	mux := newTransactionsMux(service, nil, nil)

	response := serveTransaction(mux, http.MethodGet, "/transactions", "")
	body := response.Body.String()
	if !strings.Contains(body, `<span class="transaction-category">Salary</span>`) ||
		strings.Contains(body, "No description") || strings.Contains(body, "transaction-comment") {
		t.Fatalf("ledger did not render the no-comment hierarchy: %s", body)
	}
}

func TestCreateTransactionUsesSelectedAccount(t *testing.T) {
	service := &transactionServiceFake{}
	mux := newTransactionsMux(service, nil, nil)
	accountID := uuid.New()
	categoryID := uuid.New()
	form := url.Values{
		"account_id":  {accountID.String()},
		"category_id": {categoryID.String()},
		"type":        {"expense"},
		"amount":      {"12.34"},
		"occurred_at": {"2026-07-12T14:30"},
		"description": {"Lunch"},
	}.Encode()

	response := serveTransaction(mux, http.MethodPost, "/transactions", form)
	if response.Code != http.StatusSeeOther ||
		response.Header().Get("Location") != "/transactions" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	if service.created.AccountID != accountID || service.created.CategoryID != categoryID ||
		service.created.Type != "expense" || service.created.Amount != "12.34" ||
		!service.created.OccurredAt.Equal(time.Date(2026, 7, 12, 14, 30, 0, 0, time.UTC)) ||
		service.created.Description != "Lunch" {
		t.Fatalf("unexpected create input: %+v", service.created)
	}
}

func TestCreateTransactionConvertsBrowserLocalTimeToUTC(t *testing.T) {
	service := &transactionServiceFake{}
	mux := newTransactionsMux(service, nil, nil)
	form := url.Values{
		"account_id":  {uuid.NewString()},
		"category_id": {uuid.NewString()},
		"type":        {"expense"},
		"amount": {
			"12.34",
		},
		"occurred_at":             {"2026-07-12T14:30"},
		"timezone_offset_minutes": {"-180"},
	}.Encode()

	response := serveTransaction(mux, http.MethodPost, "/transactions", form)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect, got %d: %s", response.Code, response.Body.String())
	}
	want := time.Date(2026, 7, 12, 11, 30, 0, 0, time.UTC)
	if !service.created.OccurredAt.Equal(want) {
		t.Fatalf("expected %s, got %s", want, service.created.OccurredAt)
	}
}

func TestCreateTransactionTriggersReactiveRefreshForHTMX(t *testing.T) {
	service := &transactionServiceFake{}
	mux := newTransactionsMux(service, nil, nil)
	form := url.Values{
		"account_id": {uuid.NewString()}, "category_id": {uuid.NewString()}, "type": {"expense"},
		"amount": {"12.34"}, "occurred_at": {"2026-07-12T14:30"},
	}.Encode()

	response := serveTransactionHTMX(mux, http.MethodPost, "/transactions", form)
	if response.Code != http.StatusNoContent ||
		response.Header().Get("HX-Trigger") != "transactionChanged" {
		t.Fatalf("expected reactive success event, got %d %v", response.Code, response.Header())
	}
	if response.Body.Len() != 0 {
		t.Fatalf("expected empty reactive response, got %q", response.Body.String())
	}
}

func TestTransactionValidationRetargetsDrawerAndPreservesLocalTime(t *testing.T) {
	accountID, categoryID := uuid.New(), uuid.New()
	service := &transactionServiceFake{err: transactions.ErrInvalidInput}
	mux := newTransactionsMux(
		service,
		[]accounts.AccountView{
			{UUID: accountID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"}},
		},
		[]categories.Category{{ID: categoryID, Name: "Food", Type: categories.Expense}},
	)
	form := url.Values{
		"account_id": {
			accountID.String(),
		},
		"category_id":             {categoryID.String()},
		"type":                    {"expense"},
		"amount":                  {"bad"},
		"occurred_at":             {"2026-07-12T14:30"},
		"timezone_offset_minutes": {"-180"},
	}.Encode()

	response := serveTransactionHTMX(mux, http.MethodPost, "/transactions", form)
	if response.Code != http.StatusUnprocessableEntity ||
		response.Header().Get("HX-Retarget") != "#form-drawer-content" {
		t.Fatalf("unexpected validation response: %d %v", response.Code, response.Header())
	}
	for _, value := range []string{
		`value="bad"`, `value="2026-07-12T14:30"`,
		`data-preserve-local`, "Check the transaction details.",
	} {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("validation response missing %q: %s", value, response.Body.String())
		}
	}
}

func TestEditTransactionKeepsItsArchivedAccountAvailable(t *testing.T) {
	accountID, categoryID, transactionID := uuid.New(), uuid.New(), uuid.New()
	service := &transactionServiceFake{
		item: transactions.View{Transaction: transactions.Transaction{
			ID:          transactionID,
			AccountID:   accountID,
			CategoryID:  categoryID,
			Type:        transactions.Expense,
			AmountCents: 1200,
			OccurredAt:  time.Date(2026, 7, 12, 10, 0, 0, 0, time.UTC),
		}},
	}
	mux := newTransactionsMux(
		service,
		[]accounts.AccountView{
			{
				UUID:     accountID,
				Name:     "Old cash",
				Archived: true,
				Currency: accounts.CurrencyView{Code: "USD"},
			},
		},
		[]categories.Category{{ID: categoryID, Name: "Food", Type: categories.Expense}},
	)

	response := serveTransactionHTMX(
		mux,
		http.MethodGet,
		"/transactions/"+transactionID.String()+"/edit",
		"",
	)
	if response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `value="`+accountID.String()+`" selected`) ||
		!strings.Contains(response.Body.String(), "Old cash — USD") ||
		!strings.Contains(
			response.Body.String(),
			`action="/transactions/`+transactionID.String()+`/delete"`,
		) ||
		!strings.Contains(
			response.Body.String(),
			"Remove this entry permanently from the ledger.",
		) {
		t.Fatalf(
			"archived account missing from edit form: %d %s",
			response.Code,
			response.Body.String(),
		)
	}
}

func TestEditTransactionValidationKeepsDeleteActionInDrawer(t *testing.T) {
	accountID, categoryID, transactionID := uuid.New(), uuid.New(), uuid.New()
	mux := newTransactionsMux(
		&transactionServiceFake{err: transactions.ErrInvalidInput},
		[]accounts.AccountView{
			{UUID: accountID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"}},
		},
		[]categories.Category{{ID: categoryID, Name: "Food", Type: categories.Expense}},
	)
	form := url.Values{
		"account_id": {
			accountID.String(),
		},
		"category_id": {categoryID.String()},
		"type":        {"expense"},
		"amount":      {"bad"},
		"occurred_at": {"2026-07-12T14:30"},
	}.Encode()

	response := serveTransactionHTMX(
		mux,
		http.MethodPost,
		"/transactions/"+transactionID.String()+"/update",
		form,
	)
	if response.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(
			response.Body.String(),
			`action="/transactions/`+transactionID.String()+`/delete"`,
		) ||
		!strings.Contains(response.Body.String(), "Delete transaction") {
		t.Fatalf(
			"edit validation lost its delete action: %d %s",
			response.Code,
			response.Body.String(),
		)
	}
}

func TestNewTransferFormExplainsExactAmountsRateAndCommission(t *testing.T) {
	sourceID, destinationID, categoryID := uuid.New(), uuid.New(), uuid.New()
	mux := newTransactionsMux(
		&transactionServiceFake{},
		[]accounts.AccountView{
			{UUID: sourceID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"}},
			{UUID: destinationID, Name: "Reserve", Currency: accounts.CurrencyView{Code: "EUR"}},
		},
		[]categories.Category{{ID: categoryID, Name: "Bank fees", Type: categories.Expense}},
	)

	response := serveTransactionHTMX(mux, http.MethodGet, "/transfers/new", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	for _, value := range []string{
		`data-transfer-form`, `name="source_account_id"`, `name="destination_account_id"`,
		`name="source_amount"`, `name="destination_amount"`, `name="exchange_rate"`,
		`name="commission_side"`, "Bank fees", `data-transfer-summary`,
		"Enter any two values; Fin calculates the third.",
	} {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("transfer form missing %q: %s", value, response.Body.String())
		}
	}
}

func TestCreateTransferParsesBrowserTimeAndCommission(t *testing.T) {
	sourceID, destinationID, categoryID := uuid.New(), uuid.New(), uuid.New()
	service := &transactionServiceFake{}
	mux := newTransactionsMux(
		service,
		[]accounts.AccountView{
			{UUID: sourceID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"}},
			{UUID: destinationID, Name: "Reserve", Currency: accounts.CurrencyView{Code: "EUR"}},
		},
		[]categories.Category{{ID: categoryID, Name: "Bank fees", Type: categories.Expense}},
	)
	form := url.Values{
		"source_account_id": {sourceID.String()}, "destination_account_id": {destinationID.String()},
		"source_amount": {"100.00"}, "destination_amount": {"92.35"}, "exchange_rate": {"0.9235"},
		"commission_side": {"destination"}, "commission_amount": {"1.25"},
		"commission_category_id": {categoryID.String()}, "occurred_at": {"2026-08-12T15:30"},
		"timezone_offset_minutes": {"-180"}, "description": {"Reserve"},
	}.Encode()

	response := serveTransactionHTMX(mux, http.MethodPost, "/transfers", form)
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", response.Code, response.Body.String())
	}
	wantTime := time.Date(2026, time.August, 12, 12, 30, 0, 0, time.UTC)
	if service.transferInput.SourceAccountID != sourceID ||
		service.transferInput.DestinationAccountID != destinationID ||
		service.transferInput.CommissionCategoryID != categoryID ||
		service.transferInput.CommissionSide != "destination" ||
		!service.transferInput.OccurredAt.Equal(wantTime) {
		t.Fatalf("unexpected transfer input: %+v", service.transferInput)
	}
}

func TestRateSuggestionRequiresExplicitApply(t *testing.T) {
	sourceID, destinationID := uuid.New(), uuid.New()
	service := &transactionServiceFake{suggestion: transactions.RateSuggestion{
		Rate: "0.9235", OccurredAt: time.Date(2026, time.August, 10, 9, 0, 0, 0, time.UTC),
	}}
	mux := newTransactionsMux(service, nil, nil)
	response := serveTransactionHTMX(
		mux,
		http.MethodGet,
		"/transfers/rate-suggestion?source_account_id="+sourceID.String()+
			"&destination_account_id="+destinationID.String(),
		"",
	)
	for _, value := range []string{"Last used", "0.9235", "10 Aug 2026", `data-rate-apply="0.9235"`} {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("rate suggestion missing %q: %s", value, response.Body.String())
		}
	}
}

func TestLedgerRendersTransferAsOneLogicalRow(t *testing.T) {
	transferID, sourceID, destinationID, categoryID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	item := transactions.TransferView{
		Transfer: transactions.Transfer{
			ID:          transferID,
			Source:      transactions.Transaction{AccountID: sourceID, AmountCents: 10000},
			Destination: transactions.Transaction{AccountID: destinationID, AmountCents: 9235},
			Commission: &transactions.Transaction{
				AccountID: destinationID, CategoryID: categoryID, AmountCents: 125,
			},
			CommissionSide: transactions.CommissionDestination,
			ExchangeRate:   "0.9235", OccurredAt: time.Date(2026, time.August, 12, 10, 0, 0, 0, time.UTC),
			Description: "Reserve",
		},
		SourceAccountName: "Cash", SourceCurrencyCode: "USD", SourceCurrencySymbol: "$",
		DestinationAccountName: "Savings", DestinationCurrencyCode: "EUR", DestinationCurrencySymbol: "€",
		CommissionCategoryName:  "Bank fees",
		SourceBalanceAfterCents: 50000, DestinationBalanceAfterCents: 19235,
	}
	service := &transactionServiceFake{ledgerEvents: []transactions.LedgerEvent{{
		Kind: transactions.ActivityTransfer, OccurredAt: item.OccurredAt, Transfer: &item,
	}}}
	mux := newTransactionsMux(service, nil, nil)
	response := serveTransaction(mux, http.MethodGet, "/transactions", "")
	body := response.Body.String()
	for _, value := range []string{
		"Transfer", "Reserve", "Cash", "Savings", "−$100.00 USD", "+€92.35 EUR",
		"1 USD = 0.9235 EUR", "Fee 1.25 EUR · Bank fees · charged to Savings",
		"/transfers/" + transferID.String() + "/edit",
	} {
		if !strings.Contains(body, value) {
			t.Fatalf("logical transfer row missing %q: %s", value, body)
		}
	}
	if strings.Count(body, `/transfers/`+transferID.String()+`/edit`) != 2 {
		// DrawerLink emits href and hx-get for one logical details control.
		t.Fatalf("expected one logical transfer action: %s", body)
	}
}

func newTransactionsMux(
	service *transactionServiceFake,
	accountList []accounts.AccountView,
	categoryList []categories.Category,
) *http.ServeMux {
	mux := http.NewServeMux()
	transactionsweb.NewHandler(
		service, service,
		accountQueriesFake{accounts: accountList},
		categoryQueriesFake{categories: categoryList},
	).
		RegisterRoutes(mux)
	return mux
}

func serveTransaction(
	handler http.Handler,
	method, target, body string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	request = request.WithContext(
		identity.WithPrincipal(request.Context(), identity.Principal{UserID: uuid.New()}),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func serveTransactionHTMX(
	handler http.Handler,
	method, target, body string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	request.Header.Set("HX-Request", "true")
	request = request.WithContext(
		identity.WithPrincipal(request.Context(), identity.Principal{UserID: uuid.New()}),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
