package web_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/overview"
	overviewweb "github.com/suljis/fin/internal/modules/overview/web"
)

type queriesFake struct {
	projection overview.Projection
	err        error
	currency   string
}

func (f *queriesFake) Get(
	_ context.Context,
	_ uuid.UUID,
	currency string,
) (overview.Projection, error) {
	f.currency = currency
	return f.projection, f.err
}

func TestOverviewRendersRealProjectionAndHTMXFragment(t *testing.T) {
	now := time.Date(2026, time.August, 11, 12, 0, 0, 0, time.UTC)
	accountID, transactionID := uuid.New(), uuid.New()
	fake := &queriesFake{projection: overview.Projection{
		Currencies: []overview.Currency{
			{Code: "EUR", Name: "Euro", Symbol: "€"},
			{Code: "USD", Name: "US Dollar", Symbol: "$"},
		},
		Currency: overview.Currency{
			Code:   "USD",
			Name:   "US Dollar",
			Symbol: "$",
		},
		CurrentBalanceCents: -123456,
		Accounts: []overview.Account{
			{ID: accountID, Name: "A very long household reserve account", BalanceCents: -123456},
		},
		Periods: []overview.Period{
			{
				Key:         "1m",
				Label:       "1M",
				From:        now.AddDate(0, -1, 0),
				To:          now,
				ChangeCents: -3456,
				Points: []overview.PositionPoint{
					{At: now.AddDate(0, -1, 0), BalanceCents: -120000},
					{At: now, BalanceCents: -123456},
				},
			},
		},
		RecentTransactions: []overview.Transaction{
			{
				ID:             transactionID,
				AccountID:      accountID,
				Type:           "expense",
				AmountCents:    1299,
				OccurredAt:     now,
				Description:    "Квитки на потяг",
				CategoryName:   "Travel",
				AccountName:    "A very long household reserve account",
				CurrencyCode:   "USD",
				CurrencyName:   "US Dollar",
				CurrencySymbol: "$",
			},
		},
	}}
	handler := overviewweb.NewHandler(fake)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	request := authenticatedRequest("/?currency=usd")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	body := response.Body.String()
	for _, value := range []string{
		`<title>Overview — Fin</title>`, `id="overview-content"`, `value="USD" selected`, `−$1,234.56`,
		`−$34.56 over one month`, `A very long household reserve account`, `Квитки на потяг`,
		`/transactions/` + transactionID.String() + `/edit`, `class="interactive-row" data-row-link`,
		`class="row-link overview-transaction-link"`, `class="row-open-control"`,
		`aria-label="Open Travel — Квитки на потяг"`, `<th scope="col">Description</th>`,
		`"currency":"USD"`, `data-chart-period="1m"`, `src="/assets/charts.js"`,
	} {
		if !strings.Contains(body, value) {
			t.Fatalf("overview missing %q: %s", value, body)
		}
	}
	for _, synthetic := range []string{
		"Synthetic", "What changed", "Family summer trip", "Can I afford this?",
	} {
		if strings.Contains(body, synthetic) {
			t.Fatalf("overview retained synthetic content %q: %s", synthetic, body)
		}
	}
	for _, obsolete := range []string{`>Details</a>`, `hx-get="/"`} {
		if strings.Contains(body, obsolete) {
			t.Fatalf("overview retained obsolete interaction %q: %s", obsolete, body)
		}
	}
	if strings.Count(body, `<select name="currency"`) != 2 {
		t.Fatalf("overview must render both desktop and dialog currency controls: %s", body)
	}
	if fake.currency != "usd" {
		t.Fatalf("currency query was not forwarded: %q", fake.currency)
	}

	fragmentRequest := authenticatedRequest("/?currency=USD")
	fragmentRequest.Header.Set("HX-Request", "true")
	fragmentResponse := httptest.NewRecorder()
	mux.ServeHTTP(fragmentResponse, fragmentRequest)
	if strings.Contains(fragmentResponse.Body.String(), "<!doctype html>") ||
		strings.Contains(fragmentResponse.Body.String(), `src="/assets/charts.js"`) {
		t.Fatalf("HTMX response was not a focused fragment: %s", fragmentResponse.Body.String())
	}
}

func TestOverviewRendersTransferAsOnePairedActivity(t *testing.T) {
	transferID := uuid.New()
	fake := &queriesFake{projection: overview.Projection{RecentTransactions: []overview.Transaction{{
		ID: transferID, Kind: "transfer", OccurredAt: time.Now(), AmountCents: 10000,
		AccountName: "Daily cash", CurrencyCode: "USD", CurrencySymbol: "$",
		DestinationAmountCents: 9235, DestinationAccountName: "Euro reserve",
		DestinationCurrencyCode: "EUR", DestinationCurrencySymbol: "€",
	}}}}
	handler := overviewweb.NewHandler(fake)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, authenticatedRequest("/"))
	body := response.Body.String()
	for _, value := range []string{
		"Recent activity", "/transfers/" + transferID.String() + "/edit",
		"Daily cash → Euro reserve", "−$100.00", "+€92.35", "USD → EUR",
		"New transfer",
	} {
		if !strings.Contains(body, value) {
			t.Fatalf("overview missing transfer value %q: %s", value, body)
		}
	}
}

func TestOverviewRendersActionableEmptyStates(t *testing.T) {
	handler := overviewweb.NewHandler(&queriesFake{})
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, authenticatedRequest("/"))
	body := response.Body.String()
	for _, value := range []string{
		"No accounts currently contribute", `href="/accounts/new"`,
		"No transactions have been recorded", `href="/transactions/new"`,
	} {
		if !strings.Contains(body, value) {
			t.Fatalf("empty overview missing %q: %s", value, body)
		}
	}
	if strings.Contains(body, "position-chart-data") {
		t.Fatalf("empty overview rendered a chart: %s", body)
	}
}

func TestOverviewHandlesAuthenticationAndQueryFailure(t *testing.T) {
	tests := []struct {
		name          string
		fake          *queriesFake
		authenticated bool
		status        int
		message       string
	}{
		{
			name:    "unauthenticated",
			fake:    &queriesFake{},
			status:  http.StatusUnauthorized,
			message: "Authentication required.",
		},
		{
			name:          "query failure",
			fake:          &queriesFake{err: errors.New("database details")},
			authenticated: true,
			status:        http.StatusInternalServerError,
			message:       "The overview could not be loaded. Try again.",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := overviewweb.NewHandler(test.fake)
			mux := http.NewServeMux()
			handler.RegisterRoutes(mux)
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.authenticated {
				request = authenticatedRequest("/")
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.status ||
				!strings.Contains(response.Body.String(), test.message) ||
				strings.Contains(response.Body.String(), "database details") {
				t.Fatalf("unexpected status response: %d %s", response.Code, response.Body.String())
			}
		})
	}
}

func authenticatedRequest(target string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	principal := identity.Principal{UserID: uuid.New(), Email: "person@example.com"}
	return request.WithContext(identity.WithPrincipal(request.Context(), principal))
}
