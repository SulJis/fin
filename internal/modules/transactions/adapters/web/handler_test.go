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
	identity "github.com/suljis/fin/internal/modules/identity/queries"
	"github.com/suljis/fin/internal/modules/transactions"
	transactionsweb "github.com/suljis/fin/internal/modules/transactions/adapters/web"
	"github.com/suljis/fin/internal/pagination"
)

type transactionServiceFake struct {
	created transactions.Input
}

func (f *transactionServiceFake) Create(_ context.Context, _ uuid.UUID, input transactions.Input) (uuid.UUID, error) {
	f.created = input
	return uuid.New(), nil
}

func (*transactionServiceFake) List(context.Context, uuid.UUID, transactions.Filter, pagination.Page) (pagination.Result[transactions.View], error) {
	return pagination.Result[transactions.View]{Page: pagination.New(1, 10)}, nil
}

func (*transactionServiceFake) Update(context.Context, uuid.UUID, uuid.UUID, transactions.Input) error {
	return nil
}
func (*transactionServiceFake) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type accountQueriesFake struct{ accounts []accounts.AccountView }

func (f accountQueriesFake) List(context.Context, pagination.Page) (pagination.Result[accounts.AccountView], error) {
	return pagination.Result[accounts.AccountView]{Items: f.accounts, Page: pagination.New(1, pagination.MaxPageSize)}, nil
}

type categoryQueriesFake struct{ categories []categories.Category }

func (f categoryQueriesFake) List(_ context.Context, _ uuid.UUID, _ pagination.Page) (pagination.Result[categories.Category], error) {
	return pagination.Result[categories.Category]{Items: f.categories, Page: pagination.New(1, pagination.MaxPageSize)}, nil
}

func TestTransactionsPageRendersAccountSelector(t *testing.T) {
	accountID := uuid.New()
	categoryID := uuid.New()
	mux := newTransactionsMux(&transactionServiceFake{}, []accounts.AccountView{{
		UUID: accountID, Name: "Cash", Currency: accounts.CurrencyView{Code: "USD"},
	}}, []categories.Category{{ID: categoryID, Name: "Food", Type: categories.Expense}})

	response := serveTransaction(mux, http.MethodGet, "/transactions", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	for _, value := range []string{
		`<select name="account_id" required>`,
		`value="` + accountID.String() + `"`,
		`<select name="category_id" required>`,
		`value="` + categoryID.String() + `"`,
		`<select name="type" required>`,
	} {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("page missing %q: %s", value, response.Body.String())
		}
	}
	if strings.Contains(response.Body.String(), "@accountSelect") {
		t.Fatalf("page contains an unrendered account selector: %s", response.Body.String())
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
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/transactions" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	if service.created.AccountID != accountID || service.created.CategoryID != categoryID ||
		service.created.Type != "expense" || service.created.Amount != "12.34" ||
		!service.created.OccurredAt.Equal(time.Date(2026, 7, 12, 14, 30, 0, 0, time.UTC)) ||
		service.created.Description != "Lunch" {
		t.Fatalf("unexpected create input: %+v", service.created)
	}
}

func newTransactionsMux(service *transactionServiceFake, accountList []accounts.AccountView, categoryList []categories.Category) *http.ServeMux {
	mux := http.NewServeMux()
	transactionsweb.NewHandler(service, service, accountQueriesFake{accounts: accountList}, categoryQueriesFake{categories: categoryList}).RegisterRoutes(mux)
	return mux
}

func serveTransaction(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	request = request.WithContext(identity.WithPrincipal(request.Context(), identity.Principal{UserID: uuid.New()}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
