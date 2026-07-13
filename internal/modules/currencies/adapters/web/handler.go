package web

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/a-h/templ"

	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/pagination"
)

const pageSize = 10

type Commands interface {
	Create(context.Context, string, string, string) (string, error)
	Update(context.Context, string, string, string, string) error
	Delete(context.Context, string) error
}
type Queries interface {
	List(context.Context, pagination.Page) (pagination.Result[currencies.CurrencyView], error)
}
type Handler struct {
	commands Commands
	queries  Queries
}
type pageData struct {
	Currencies                []currencies.CurrencyView
	Code, Name, Symbol, Error string
	Page                      int
	HasNext                   bool
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /currencies", h.list)
	mux.HandleFunc("POST /currencies", h.create)
	mux.HandleFunc("POST /currencies/{code}/update", h.update)
	mux.HandleFunc("POST /currencies/{code}/delete", h.delete)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	h.show(w, r, "", "", "", http.StatusOK)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	code, name, symbol := r.FormValue("code"), r.FormValue("name"), r.FormValue("symbol")
	if _, err := h.commands.Create(r.Context(), code, name, symbol); err != nil {
		h.failure(w, r, code, name, symbol, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	err := h.commands.Update(r.Context(), r.PathValue("code"), r.FormValue("code"), r.FormValue("name"), r.FormValue("symbol"))
	if err != nil {
		h.failure(w, r, "", "", "", err)
		return
	}
	h.success(w, r)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.commands.Delete(r.Context(), r.PathValue("code")); err != nil {
		h.failure(w, r, "", "", "", err)
		return
	}
	h.success(w, r)
}

func (h *Handler) show(w http.ResponseWriter, r *http.Request, code, name, symbol string, status int) {
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(number, pageSize)
	list, err := h.queries.List(r.Context(), page)
	if err != nil {
		render(w, r, 500, statusPage(500, "An unexpected error occurred."))
		return
	}
	data := pageData{Currencies: list.Items, Code: code, Name: name, Symbol: symbol, Page: page.Number, HasNext: page.Offset()+len(list.Items) < list.Total}
	component := templ.Component(currenciesPage(data))
	if r.Header.Get("HX-Request") == "true" {
		component = currenciesContent(data)
	}
	render(w, r, status, component)
}

func (h *Handler) failure(w http.ResponseWriter, r *http.Request, code, name, symbol string, err error) {
	status, message := 422, err.Error()
	if errors.Is(err, currencies.ErrConflict) {
		status, message = 409, "Currency already exists or is referenced."
	} else if errors.Is(err, currencies.ErrNotFound) {
		render(w, r, 404, statusPage(404, "Currency not found."))
		return
	} else if !errors.Is(err, currencies.ErrInvalidCode) && !errors.Is(err, currencies.ErrInvalidName) {
		render(w, r, 500, statusPage(500, "An unexpected error occurred."))
		return
	}
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(number, pageSize)
	list, dataErr := h.queries.List(r.Context(), page)
	if dataErr != nil {
		render(w, r, 500, statusPage(500, "An unexpected error occurred."))
		return
	}
	data := pageData{Currencies: list.Items, Code: code, Name: name, Symbol: symbol, Error: message, Page: page.Number, HasNext: page.Offset()+len(list.Items) < list.Total}
	component := templ.Component(currenciesPage(data))
	if r.Header.Get("HX-Request") == "true" {
		component = currenciesContent(data)
	}
	render(w, r, status, component)
}

func (h *Handler) success(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, "/currencies", http.StatusSeeOther)
		return
	}
	h.show(w, r, "", "", "", http.StatusOK)
}

func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}
