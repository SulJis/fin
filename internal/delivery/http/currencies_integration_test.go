package http

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/suljis/fin/internal/adapters/memory"
	appaccount "github.com/suljis/fin/internal/application/account"
	httpview "github.com/suljis/fin/internal/delivery/http/view"
	queryaccount "github.com/suljis/fin/internal/query/account"
	querycurrency "github.com/suljis/fin/internal/query/currency"
	"github.com/suljis/fin/pkg/logging"
)

func TestCurrenciesEndpointReturnsSeededCurrencies(t *testing.T) {
	t.Parallel()

	handler := testHTTPHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/currencies", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, res.Code, res.Body.String())
	}

	if got := res.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected content type application/json, got %q", got)
	}

	var body httpview.CurrencyList
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response body: %v", err)
	}

	if body.Total != 3 {
		t.Fatalf("expected total 3, got %d", body.Total)
	}
	if body.Page != 1 {
		t.Fatalf("expected page 1, got %d", body.Page)
	}
	if body.PageSize != 10 {
		t.Fatalf("expected page_size 10, got %d", body.PageSize)
	}
	if len(body.Currencies) != 3 {
		t.Fatalf("expected 3 currencies, got %d", len(body.Currencies))
	}

	gotByCode := make(map[string]httpview.Currency, len(body.Currencies))
	for _, currency := range body.Currencies {
		gotByCode[currency.Code] = currency
	}

	assertCurrency(t, gotByCode, "USD", "US Dollar", "$")
	assertCurrency(t, gotByCode, "EUR", "Euro", "€")
	assertCurrency(t, gotByCode, "UAH", "Ukrainian Hryvnia", "₴")
}

func TestCurrenciesEndpointAppliesPaginationQueryParams(t *testing.T) {
	t.Parallel()

	handler := testHTTPHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/currencies?page=2&page_size=2", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, res.Code, res.Body.String())
	}

	var body httpview.CurrencyList
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response body: %v", err)
	}

	if body.Total != 3 {
		t.Fatalf("expected total 3, got %d", body.Total)
	}
	if body.Page != 2 {
		t.Fatalf("expected page 2, got %d", body.Page)
	}
	if body.PageSize != 2 {
		t.Fatalf("expected page_size 2, got %d", body.PageSize)
	}
	if len(body.Currencies) != 1 {
		t.Fatalf("expected 1 currency on the second page, got %d", len(body.Currencies))
	}
}

func testHTTPHandler(t *testing.T) http.Handler {
	t.Helper()

	store, err := memory.NewStore()
	if err != nil {
		t.Fatalf("create store: %v", err)
	}

	txManager := memory.NewTransactionManager(store)
	accountRepo := memory.NewAccountRepository(store)
	currencyRepo := memory.NewCurrencyRepository(store)
	accountCommandHandler := appaccount.NewCommandHandler(accountRepo, currencyRepo, txManager)
	accountQueryHandler := queryaccount.NewQueryHandler(memory.NewAccountQueryRepo(store))
	currencyQueryHandler := querycurrency.NewQueryHandler(memory.NewCurrenciesQueryRepo(store))

	logger := logging.New(slog.NewTextHandler(io.Discard, nil))
	handler := newHttpHandler(
		NewDependencies(
			accountCommandHandler,
			accountQueryHandler,
			currencyQueryHandler,
		),
		logger,
	)

	return *handler
}

func assertCurrency(t *testing.T, gotByCode map[string]httpview.Currency, code, wantName, wantSymbol string) {
	t.Helper()

	currency, ok := gotByCode[code]
	if !ok {
		t.Fatalf("expected currency with code %q", code)
	}
	if currency.Name != wantName {
		t.Fatalf("expected currency %q to have name %q, got %q", code, wantName, currency.Name)
	}
	if currency.Symbol != wantSymbol {
		t.Fatalf("expected currency %q to have symbol %q, got %q", code, wantSymbol, currency.Symbol)
	}
}
