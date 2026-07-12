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

	"github.com/suljis/fin/internal/ledger/accounts"
	accountsweb "github.com/suljis/fin/internal/ledger/accounts/web"
	"github.com/suljis/fin/internal/ledger/currencies"
	"github.com/suljis/fin/internal/pagination"
)

type commandFake struct {
	createID uuid.UUID
	err      error
}

func (f commandFake) Create(context.Context, string, string) (uuid.UUID, error) {
	return f.createID, f.err
}
func (f commandFake) Rename(context.Context, uuid.UUID, string) error { return f.err }
func (f commandFake) Archive(context.Context, uuid.UUID) error        { return f.err }
func (f commandFake) Unarchive(context.Context, uuid.UUID) error      { return f.err }
func (f commandFake) Delete(context.Context, uuid.UUID) error         { return f.err }

type accountQueryFake struct {
	account accounts.AccountView
	list    pagination.Result[accounts.AccountView]
	err     error
}

func (f accountQueryFake) Get(context.Context, uuid.UUID) (accounts.AccountView, error) {
	return f.account, f.err
}

func (f accountQueryFake) List(
	context.Context,
	pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	return f.list, f.err
}

type currencyQueryFake struct{ err error }

func (f currencyQueryFake) List(
	context.Context,
	pagination.Page,
) (pagination.Result[currencies.CurrencyView], error) {
	return pagination.Result[currencies.CurrencyView]{
		Items: []currencies.CurrencyView{{Code: "USD", Name: "US Dollar", Symbol: "$"}},
		Page:  pagination.New(1, pagination.MaxPageSize),
		Total: 1,
	}, f.err
}

func newMux(commands commandFake, queries accountQueryFake) *http.ServeMux {
	mux := http.NewServeMux()
	accountsweb.NewHandler(commands, queries, currencyQueryFake{}).RegisterRoutes(mux)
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

	full := serve(mux, http.MethodGet, "/app/accounts", "", false)
	if full.Code != http.StatusOK || !strings.Contains(full.Body.String(), "<!doctype html>") ||
		!strings.Contains(full.Body.String(), "Create account") ||
		!strings.Contains(full.Body.String(), "Next") {
		t.Fatalf("unexpected full page: %d %s", full.Code, full.Body.String())
	}

	fragment := serve(mux, http.MethodGet, "/app/accounts", "", true)
	if fragment.Code != http.StatusOK || strings.Contains(fragment.Body.String(), "<!doctype html>") ||
		!strings.Contains(fragment.Body.String(), `id="account-list"`) {
		t.Fatalf("unexpected fragment: %d %s", fragment.Code, fragment.Body.String())
	}
}

func TestCreateValidationPreservesValues(t *testing.T) {
	mux := newMux(
		commandFake{err: accounts.ErrInvalidName},
		accountQueryFake{list: pagination.Result[accounts.AccountView]{Page: pagination.New(1, 10)}},
	)
	form := url.Values{"name": {"Wallet"}, "currency_code": {"USD"}}.Encode()
	response := serve(mux, http.MethodPost, "/app/accounts", form, true)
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

func TestDetailShowsArchiveStateAndMutationFragment(t *testing.T) {
	id := uuid.New()
	queries := accountQueryFake{account: accounts.AccountView{
		UUID: id, Name: "Cash", Archived: true,
		Currency: accounts.CurrencyView{Code: "USD", Name: "US Dollar", Symbol: "$"},
	}}
	mux := newMux(commandFake{}, queries)

	page := serve(mux, http.MethodGet, "/app/accounts/"+id.String(), "", false)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Unarchive") ||
		strings.Contains(page.Body.String(), ">Archive</button>") {
		t.Fatalf("unexpected detail: %d %s", page.Code, page.Body.String())
	}

	fragment := serve(mux, http.MethodPost, "/app/accounts/"+id.String()+"/unarchive", "", true)
	if fragment.Code != http.StatusOK || strings.Contains(fragment.Body.String(), "<!doctype html>") ||
		!strings.Contains(fragment.Body.String(), `id="account-content"`) {
		t.Fatalf("unexpected mutation response: %d %s", fragment.Code, fragment.Body.String())
	}
}

func TestDeleteRedirectsBothClients(t *testing.T) {
	id := uuid.NewString()
	mux := newMux(commandFake{}, accountQueryFake{})

	ordinary := serve(mux, http.MethodPost, "/app/accounts/"+id+"/delete", "", false)
	if ordinary.Code != http.StatusSeeOther || ordinary.Header().Get("Location") != "/app/accounts" {
		t.Fatalf("unexpected ordinary redirect: %d %v", ordinary.Code, ordinary.Header())
	}

	htmx := serve(mux, http.MethodPost, "/app/accounts/"+id+"/delete", "", true)
	if htmx.Code != http.StatusOK || htmx.Header().Get("HX-Redirect") != "/app/accounts" {
		t.Fatalf("unexpected HTMX redirect: %d %v", htmx.Code, htmx.Header())
	}
}

func TestErrorsAndAssetUseHTMLContracts(t *testing.T) {
	mux := newMux(commandFake{}, accountQueryFake{err: errors.New("database secret")})

	failure := serve(mux, http.MethodGet, "/app/accounts/"+uuid.NewString(), "", false)
	if failure.Code != http.StatusInternalServerError ||
		strings.Contains(failure.Body.String(), "database secret") ||
		!strings.Contains(failure.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("unsafe error response: %d %s", failure.Code, failure.Body.String())
	}

	asset := serve(mux, http.MethodGet, "/app/assets/htmx.min.js", "", false)
	if asset.Code != http.StatusOK || !strings.Contains(asset.Body.String(), "htmx") ||
		!strings.Contains(asset.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("unexpected asset: %d %v", asset.Code, asset.Header())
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
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
