package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/suljis/fin/internal/modules/currencies"
	currenciesweb "github.com/suljis/fin/internal/modules/currencies/web"
	"github.com/suljis/fin/internal/pagination"
)

type currencyCommandsFake struct {
	code, name, symbol string
	err                error
}

func (f *currencyCommandsFake) Create(
	_ context.Context,
	code, name, symbol string,
) (string, error) {
	f.code, f.name, f.symbol = code, name, symbol
	return code, f.err
}

func (f *currencyCommandsFake) Update(context.Context, string, string, string, string) error {
	return f.err
}
func (f *currencyCommandsFake) Delete(context.Context, string) error { return f.err }

type currencyQueriesFake struct {
	item currencies.Currency
	list pagination.Result[currencies.CurrencyView]
	err  error
}

func (f currencyQueriesFake) Get(context.Context, string) (currencies.Currency, error) {
	return f.item, f.err
}

func (f currencyQueriesFake) List(
	context.Context,
	pagination.Page,
) (pagination.Result[currencies.CurrencyView], error) {
	return f.list, f.err
}

func TestCurrencyCatalogRendersReadOnlyRows(t *testing.T) {
	commands := &currencyCommandsFake{}
	mux := currencyMux(
		commands,
		currencyQueriesFake{list: pagination.Result[currencies.CurrencyView]{
			Items: []currencies.CurrencyView{
				{Code: "USD", Name: "US Dollar", Symbol: "$"},
			},
			Page:  pagination.New(1, 10),
			Total: 1,
		}},
	)

	response := serveCurrency(mux, http.MethodGet, "/currencies", "", false)
	body := response.Body.String()
	for _, value := range []string{
		"Currency catalog", "Control the monetary units", "1 on this page", "USD", "US Dollar",
		"New currency", "/currencies/USD/edit", `class="button--danger-quiet"`,
	} {
		if !strings.Contains(body, value) {
			t.Fatalf("catalog missing %q: %s", value, body)
		}
	}
	if strings.Contains(body, `value="USD"`) {
		t.Fatalf("catalog row rendered as an input: %s", body)
	}
}

func TestCurrencyPresetSuppliesCanonicalFields(t *testing.T) {
	commands := &currencyCommandsFake{}
	mux := currencyMux(commands, currencyQueriesFake{})
	form := url.Values{"preset_code": {"UAH"}}.Encode()

	response := serveCurrency(mux, http.MethodPost, "/currencies", form, false)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/currencies" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	if commands.code != "UAH" || commands.name != "Ukrainian Hryvnia" || commands.symbol != "₴" {
		t.Fatalf("unexpected preset values: %#v", commands)
	}
}

func TestCurrencyFormValidationRetargetsDrawer(t *testing.T) {
	commands := &currencyCommandsFake{err: currencies.ErrInvalidName}
	mux := currencyMux(commands, currencyQueriesFake{})
	form := url.Values{
		"preset_code": {"custom"},
		"code":        {"BTC"},
		"name":        {""},
		"symbol":      {"₿"},
	}.Encode()

	response := serveCurrency(mux, http.MethodPost, "/currencies", form, true)
	if response.Code != http.StatusUnprocessableEntity ||
		response.Header().Get("HX-Retarget") != "#form-drawer-content" {
		t.Fatalf("unexpected validation response: %d %v", response.Code, response.Header())
	}
	for _, value := range []string{
		`id="currency-code"`, `aria-describedby="currency-code-help"`, `value="BTC"`,
		`value="₿"`, "Enter a currency name.",
	} {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("validation response missing %q: %s", value, response.Body.String())
		}
	}
}

func currencyMux(commands *currencyCommandsFake, queries currencyQueriesFake) *http.ServeMux {
	mux := http.NewServeMux()
	currenciesweb.NewHandler(commands, queries).RegisterRoutes(mux)
	return mux
}

func serveCurrency(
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
