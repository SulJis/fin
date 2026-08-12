package web_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/currency"
	"github.com/suljis/fin/internal/modules/accounts"
	accountsweb "github.com/suljis/fin/internal/modules/accounts/web"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/pagination"
)

type commandFake struct {
	createID uuid.UUID
	err      error
}

func (f commandFake) Create(context.Context, uuid.UUID, accounts.CreateInput) (uuid.UUID, error) {
	return f.createID, f.err
}

func (f commandFake) Update(context.Context, uuid.UUID, uuid.UUID, accounts.UpdateInput) error {
	return f.err
}
func (f commandFake) Archive(context.Context, uuid.UUID, uuid.UUID) error   { return f.err }
func (f commandFake) Unarchive(context.Context, uuid.UUID, uuid.UUID) error { return f.err }
func (f commandFake) Delete(context.Context, uuid.UUID, uuid.UUID) error    { return f.err }

type accountQueryFake struct {
	account accounts.AccountView
	list    pagination.Result[accounts.AccountView]
	err     error
}

func (f accountQueryFake) Get(context.Context, uuid.UUID, uuid.UUID) (accounts.AccountView, error) {
	return f.account, f.err
}

func (f accountQueryFake) List(
	context.Context,
	uuid.UUID,
	accounts.Filter,
	pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	return f.list, f.err
}

func (f accountQueryFake) Position(
	context.Context,
	uuid.UUID,
) ([]accounts.CurrencyPosition, error) {
	return nil, f.err
}

type transactionQueryFake struct {
	items []transactions.View
	err   error
}

func (f transactionQueryFake) ListAccountActivity(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	pagination.Page,
) (pagination.Result[transactions.View], error) {
	return pagination.Result[transactions.View]{
		Items: f.items,
		Page:  pagination.New(1, 25),
		Total: len(f.items),
	}, f.err
}

type currencyQueryFake struct{ err error }

func (f currencyQueryFake) List(
	context.Context,
	pagination.Page,
) (pagination.Result[currency.View], error) {
	return pagination.Result[currency.View]{
		Items: []currency.View{{Code: "USD", Name: "US Dollar", Symbol: "$"}},
		Page:  pagination.New(1, pagination.MaxPageSize),
		Total: 1,
	}, f.err
}

func newMux(commands commandFake, queries accountQueryFake) *http.ServeMux {
	mux := http.NewServeMux()
	accountsweb.NewHandler(commands, queries, transactionQueryFake{}, currencyQueryFake{}).
		RegisterRoutes(mux)
	return mux
}

func TestListRendersDocumentAndHTMXFragment(t *testing.T) {
	account := accounts.AccountView{
		UUID: uuid.New(), Name: "Cash",
		Currency: accounts.CurrencyView{Code: "USD", Name: "US Dollar"},
	}
	mux := newMux(commandFake{}, accountQueryFake{list: pagination.Result[accounts.AccountView]{
		Items: []accounts.AccountView{account}, Page: pagination.New(1, 10), Total: 11,
	}})

	full := serve(mux, http.MethodGet, "/accounts", "", false)
	if full.Code != http.StatusOK || !strings.Contains(full.Body.String(), "<!doctype html>") ||
		!strings.Contains(full.Body.String(), "New account") ||
		!strings.Contains(full.Body.String(), "Balances, activity") ||
		!strings.Contains(full.Body.String(), "Account register") ||
		!strings.Contains(full.Body.String(), "1–1 of 11 accounts") ||
		!strings.Contains(full.Body.String(), "Next") {
		t.Fatalf("unexpected full page: %d %s", full.Code, full.Body.String())
	}
	for _, value := range []string{
		`class="interactive-row" data-row-link`,
		`class="row-link" href="/accounts/` + account.UUID.String() + `"`,
		`class="row-open-control" href="/accounts/` + account.UUID.String() +
			`" aria-label="Open Cash"`,
	} {
		if !strings.Contains(full.Body.String(), value) {
			t.Fatalf(
				"account list missing row-selection contract %q: %s",
				value,
				full.Body.String(),
			)
		}
	}

	fragment := serve(mux, http.MethodGet, "/accounts", "", true)
	if fragment.Code != http.StatusOK ||
		strings.Contains(fragment.Body.String(), "<!doctype html>") ||
		!strings.Contains(fragment.Body.String(), `id="accounts-content"`) {
		t.Fatalf("unexpected fragment: %d %s", fragment.Code, fragment.Body.String())
	}
}

func TestCreateValidationPreservesValues(t *testing.T) {
	mux := newMux(
		commandFake{err: accounts.ErrInvalidName},
		accountQueryFake{
			list: pagination.Result[accounts.AccountView]{Page: pagination.New(1, 10)},
		},
	)
	form := url.Values{
		"name":                {"Wallet"},
		"currency_code":       {"USD"},
		"type":                {"checking"},
		"opening_balance":     {"0.00"},
		"opening_date":        {"2026-07-31"},
		"include_in_position": {"on"},
	}.Encode()
	response := serve(mux, http.MethodPost, "/accounts", form, true)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", response.Code)
	}
	want := []string{`value="Wallet"`, `value="USD" selected`, "Enter an account name."}
	for _, value := range want {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("response missing %q: %s", value, response.Body.String())
		}
	}
}

func TestAccountFormRoutesRenderFocusedFragments(t *testing.T) {
	id := uuid.New()
	mux := newMux(commandFake{}, accountQueryFake{account: accounts.AccountView{
		UUID: id, Name: "Cash", Type: accounts.Savings,
		Currency: accounts.CurrencyView{Code: "USD", Name: "US Dollar"},
	}})

	create := serve(mux, http.MethodGet, "/accounts/new", "", true)
	if create.Code != http.StatusOK || strings.Contains(create.Body.String(), "<!doctype html>") ||
		!strings.Contains(create.Body.String(), `value="USD" selected`) ||
		!strings.Contains(
			create.Body.String(),
			`<select id="account-type" name="type" required>`,
		) ||
		!strings.Contains(create.Body.String(), `value="checking" selected`) ||
		!strings.Contains(create.Body.String(), `aria-describedby="account-name-help"`) ||
		!strings.Contains(create.Body.String(), `hx-target="#accounts-content"`) {
		t.Fatalf("unexpected create fragment: %d %s", create.Code, create.Body.String())
	}

	rename := serve(mux, http.MethodGet, "/accounts/"+id.String()+"/edit?origin=detail", "", true)
	if rename.Code != http.StatusOK || !strings.Contains(rename.Body.String(), `value="Cash"`) ||
		!strings.Contains(
			rename.Body.String(),
			`<select id="account-type" name="type" required>`,
		) ||
		!strings.Contains(rename.Body.String(), `value="savings" selected`) ||
		strings.Contains(rename.Body.String(), `@accountTypeSelect(data.Type)`) ||
		!strings.Contains(rename.Body.String(), `name="origin" value="detail"`) ||
		!strings.Contains(rename.Body.String(), `hx-target="#account-content"`) {
		t.Fatalf("unexpected rename fragment: %d %s", rename.Code, rename.Body.String())
	}
}

func TestDetailShowsArchiveStateAndMutationFragment(t *testing.T) {
	id := uuid.New()
	queries := accountQueryFake{account: accounts.AccountView{
		UUID: id, Name: "Cash", Archived: true,
		Currency: accounts.CurrencyView{Code: "USD", Name: "US Dollar", Symbol: "$"},
	}}
	mux := newMux(commandFake{}, queries)

	page := serve(mux, http.MethodGet, "/accounts/"+id.String(), "", false)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Unarchive") ||
		strings.Contains(page.Body.String(), ">Archive</button>") {
		t.Fatalf("unexpected detail: %d %s", page.Code, page.Body.String())
	}
	for _, value := range []string{
		`class="account-summary"`,
		`id="account-activity"`,
		`<nav class="breadcrumb" aria-label="Breadcrumb"><ol>` +
			`<li><a href="/accounts">Accounts</a></li>` +
			`<li aria-current="page">Cash</li></ol></nav>`,
		`href="/accounts/` + id.String() + `/edit?origin=detail"`,
	} {
		if !strings.Contains(page.Body.String(), value) {
			t.Fatalf("account detail missing %q: %s", value, page.Body.String())
		}
	}

	fragment := serve(mux, http.MethodPost, "/accounts/"+id.String()+"/unarchive", "", true)
	if fragment.Code != http.StatusOK ||
		strings.Contains(fragment.Body.String(), "<!doctype html>") ||
		!strings.Contains(fragment.Body.String(), `id="account-content"`) {
		t.Fatalf("unexpected mutation response: %d %s", fragment.Code, fragment.Body.String())
	}
}

func TestDeleteRedirectsBothClients(t *testing.T) {
	id := uuid.NewString()
	mux := newMux(commandFake{}, accountQueryFake{})

	ordinary := serve(mux, http.MethodPost, "/accounts/"+id+"/delete", "", false)
	if ordinary.Code != http.StatusSeeOther || ordinary.Header().Get("Location") != "/accounts" {
		t.Fatalf("unexpected ordinary redirect: %d %v", ordinary.Code, ordinary.Header())
	}

	htmx := serve(mux, http.MethodPost, "/accounts/"+id+"/delete", "", true)
	if htmx.Code != http.StatusOK || htmx.Header().Get("HX-Redirect") != "/accounts" {
		t.Fatalf("unexpected HTMX redirect: %d %v", htmx.Code, htmx.Header())
	}
}

func TestErrorsUseHTMLContracts(t *testing.T) {
	mux := newMux(commandFake{}, accountQueryFake{err: errors.New("database secret")})

	failure := serve(mux, http.MethodGet, "/accounts/"+uuid.NewString(), "", false)
	if failure.Code != http.StatusInternalServerError ||
		strings.Contains(failure.Body.String(), "database secret") ||
		!strings.Contains(failure.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("unsafe error response: %d %s", failure.Code, failure.Body.String())
	}
}

func serve(
	handler http.Handler,
	method, target, body string,
	htmx bool,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if htmx {
		request.Header.Set("HX-Request", "true")
	}
	request = request.WithContext(
		identity.WithPrincipal(request.Context(), identity.Principal{UserID: uuid.New()}),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
