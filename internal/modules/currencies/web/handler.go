package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/a-h/templ"

	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/pagination"
)

const pageSize = 10

type currencyPreset struct{ Code, Name, Symbol string }

var currencyPresets = []currencyPreset{
	{Code: "UAH", Name: "Ukrainian Hryvnia", Symbol: "₴"},
	{Code: "USD", Name: "US Dollar", Symbol: "$"},
	{Code: "EUR", Name: "Euro", Symbol: "€"},
	{Code: "GBP", Name: "Pound Sterling", Symbol: "£"},
	{Code: "PLN", Name: "Polish Zloty", Symbol: "zł"},
	{Code: "CHF", Name: "Swiss Franc", Symbol: "CHF"},
	{Code: "CAD", Name: "Canadian Dollar", Symbol: "C$"},
	{Code: "AUD", Name: "Australian Dollar", Symbol: "A$"},
	{Code: "JPY", Name: "Japanese Yen", Symbol: "¥"},
	{Code: "CNY", Name: "Chinese Yuan", Symbol: "¥"},
	{Code: "CZK", Name: "Czech Koruna", Symbol: "Kč"},
	{Code: "RON", Name: "Romanian Leu", Symbol: "lei"},
}

type Commands interface {
	Create(context.Context, string, string, string) (string, error)
	Update(context.Context, string, string, string, string) error
	Delete(context.Context, string) error
}
type Queries interface {
	Get(context.Context, string) (currencies.Currency, error)
	List(context.Context, pagination.Page) (pagination.Result[currencies.CurrencyView], error)
}
type Handler struct {
	commands Commands
	queries  Queries
}
type pageData struct {
	Currencies []currencies.CurrencyView
	Page       int
	HasNext    bool
}
type currencyFormData struct {
	Title, Intro, Action, SubmitLabel   string
	CurrentCode, PresetCode, Code, Name string
	Symbol, Error                       string
	Edit                                bool
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /currencies", h.list)
	mux.HandleFunc("GET /currencies/new", h.newForm)
	mux.HandleFunc("POST /currencies", h.create)
	mux.HandleFunc("GET /currencies/{code}/edit", h.editForm)
	mux.HandleFunc("POST /currencies/{code}/update", h.update)
	mux.HandleFunc("POST /currencies/{code}/delete", h.delete)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) { h.showList(w, r, http.StatusOK) }

func (h *Handler) newForm(w http.ResponseWriter, r *http.Request) {
	h.renderForm(w, r, http.StatusOK, newCurrencyForm(), false)
}

func (h *Handler) editForm(w http.ResponseWriter, r *http.Request) {
	currency, err := h.queries.Get(r.Context(), r.PathValue("code"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.renderForm(w, r, http.StatusOK, editCurrencyForm(currency), false)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	form := readCurrencyForm(r, false)
	code, name, symbol, err := resolveCurrencyForm(form)
	if err == nil {
		_, err = h.commands.Create(r.Context(), code, name, symbol)
	}
	if err != nil {
		h.renderFormError(w, r, form, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	form := readCurrencyForm(r, true)
	form.CurrentCode = r.PathValue("code")
	if err := h.commands.Update(
		r.Context(),
		form.CurrentCode,
		form.Code,
		form.Name,
		form.Symbol,
	); err != nil {
		h.renderFormError(w, r, form, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.commands.Delete(r.Context(), r.PathValue("code")); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) showList(w http.ResponseWriter, r *http.Request, status int) {
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(number, pageSize)
	list, err := h.queries.List(r.Context(), page)
	if err != nil {
		render(
			w,
			r,
			http.StatusInternalServerError,
			statusPage(500, "An unexpected error occurred."),
		)
		return
	}
	data := pageData{
		Currencies: list.Items,
		Page:       page.Number,
		HasNext:    page.Offset()+len(list.Items) < list.Total,
	}
	component := templ.Component(currenciesPage(data))
	if isHTMX(r) {
		component = currenciesContent(data)
	}
	render(w, r, status, component)
}

func (h *Handler) renderFormError(
	w http.ResponseWriter,
	r *http.Request,
	form currencyFormData,
	err error,
) {
	status, message := currencyError(err)
	if status >= 500 || errors.Is(err, currencies.ErrNotFound) {
		h.writeError(w, r, err)
		return
	}
	form.Error = message
	h.renderForm(w, r, status, form, true)
}

func (h *Handler) renderForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form currencyFormData,
	retarget bool,
) {
	component := templ.Component(currencyFormPage(form))
	if isHTMX(r) {
		component = currencyForm(form)
		if retarget {
			w.Header().Set("HX-Retarget", "#form-drawer-content")
			w.Header().Set("HX-Reswap", "innerHTML")
		}
	}
	render(w, r, status, component)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, message := http.StatusInternalServerError, "An unexpected error occurred."
	switch {
	case errors.Is(err, currencies.ErrNotFound):
		status, message = http.StatusNotFound, "Currency not found."
	case errors.Is(err, currencies.ErrConflict):
		status, message = http.StatusConflict, "Currency is referenced and cannot be removed."
	}
	component := templ.Component(statusPage(status, message))
	if isHTMX(r) {
		component = statusContent(status, message)
	}
	render(w, r, status, component)
}

func (h *Handler) success(w http.ResponseWriter, r *http.Request) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/currencies", http.StatusSeeOther)
		return
	}
	h.showList(w, r, http.StatusOK)
}

func newCurrencyForm() currencyFormData {
	return currencyFormData{
		Title:       "Add currency",
		Intro:       "Start with a common currency or define a custom monetary unit.",
		Action:      "/currencies",
		SubmitLabel: "Add currency",
	}
}

func editCurrencyForm(currency currencies.Currency) currencyFormData {
	return currencyFormData{
		Title:       "Edit currency",
		Intro:       "Update the catalog label and display symbol used throughout the ledger.",
		Action:      "/currencies/" + currency.Code + "/update",
		SubmitLabel: "Save currency",
		CurrentCode: currency.Code,
		Code:        currency.Code,
		Name:        currency.Name,
		Symbol:      currency.Symbol,
		Edit:        true,
	}
}

func readCurrencyForm(r *http.Request, edit bool) currencyFormData {
	form := newCurrencyForm()
	form.PresetCode = r.FormValue("preset_code")
	form.Code, form.Name, form.Symbol = r.FormValue(
		"code",
	), r.FormValue(
		"name",
	), r.FormValue(
		"symbol",
	)
	form.Edit = edit
	if edit {
		form.Title = "Edit currency"
		form.Intro = "Update the catalog label and display symbol used throughout the ledger."
		form.SubmitLabel = "Save currency"
		form.Action = "/currencies/" + r.PathValue("code") + "/update"
	}
	return form
}

func resolveCurrencyForm(form currencyFormData) (string, string, string, error) {
	if form.PresetCode == "custom" || form.PresetCode == "" {
		return form.Code, form.Name, form.Symbol, nil
	}
	for _, preset := range currencyPresets {
		if preset.Code == form.PresetCode {
			return preset.Code, preset.Name, preset.Symbol, nil
		}
	}
	return "", "", "", currencies.ErrInvalidCode
}

func currencyError(err error) (int, string) {
	switch {
	case errors.Is(err, currencies.ErrConflict):
		return http.StatusConflict, "That currency already exists or is referenced."
	case errors.Is(err, currencies.ErrInvalidCode):
		return http.StatusUnprocessableEntity, "Choose a preset or enter a currency code."
	case errors.Is(err, currencies.ErrInvalidName):
		return http.StatusUnprocessableEntity, "Enter a currency name."
	default:
		return http.StatusInternalServerError, "An unexpected error occurred."
	}
}

func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}

func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

func currencyPageURL(show bool, page int) string {
	if !show {
		return ""
	}
	return fmt.Sprintf("/currencies?page=%d", page)
}
