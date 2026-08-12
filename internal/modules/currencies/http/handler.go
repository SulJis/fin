package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/suljis/fin/internal/delivery/http/api"
	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/pagination"
)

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

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/currencies", h.create)
	mux.HandleFunc("GET /api/v1/currencies", h.list)
	mux.HandleFunc("GET /api/v1/currencies/{code}", h.get)
	mux.HandleFunc("PATCH /api/v1/currencies/{code}", h.update)
	mux.HandleFunc("DELETE /api/v1/currencies/{code}", h.delete)
}

type CurrencyView struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Code   string `json:"code"`
}
type request struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}
type CurrencyCollectionData struct {
	Items      []CurrencyView `json:"items"`
	Pagination api.Pagination `json:"pagination"`
}
type CurrencyListResponse struct {
	Data CurrencyCollectionData `json:"data"`
}

// create godoc
// @Summary Create currency
// @Tags currencies
// @Router /currencies [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	req, err := api.DecodeRequstBody[request](r)
	if err != nil {
		problem(r, w, 400, "INVALID_REQUEST", "Invalid request.")
		return
	}
	code, err := h.commands.Create(r.Context(), req.Code, req.Name, req.Symbol)
	if err != nil {
		writeError(r, w, err)
		return
	}
	currency, err := h.queries.Get(r.Context(), code)
	if err != nil {
		writeError(r, w, err)
		return
	}
	w.Header().Set("Location", "/api/v1/currencies/"+currency.Code)
	api.Created(r.Context(), w, toView(currency))
}

// list godoc
// @Summary List currencies
// @Tags currencies
// @Router /currencies [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.queries.List(r.Context(), api.ParsePaginationQueryParams(r))
	if err != nil {
		writeError(r, w, err)
		return
	}
	items := make([]CurrencyView, len(list.Items))
	for i, v := range list.Items {
		items[i] = CurrencyView{Name: v.Name, Symbol: v.Symbol, Code: v.Code}
	}
	api.OK(r.Context(), w, api.NewCollection(items, list.Page.Number, list.Page.Size, list.Total))
}

// get godoc
// @Summary Get currency
// @Tags currencies
// @Router /currencies/{code} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	currency, err := h.queries.Get(r.Context(), r.PathValue("code"))
	if err != nil {
		writeError(r, w, err)
		return
	}
	api.OK(r.Context(), w, toView(currency))
}

// update godoc
// @Summary Update currency
// @Tags currencies
// @Router /currencies/{code} [patch]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	req, err := api.DecodeRequstBody[request](r)
	if err != nil {
		problem(r, w, 400, "INVALID_REQUEST", "Invalid request.")
		return
	}
	if err = h.commands.Update(
		r.Context(),
		r.PathValue("code"),
		req.Code,
		req.Name,
		req.Symbol,
	); err != nil {
		writeError(r, w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// delete godoc
// @Summary Delete currency
// @Tags currencies
// @Router /currencies/{code} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.commands.Delete(r.Context(), r.PathValue("code")); err != nil {
		writeError(r, w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toView(c currencies.Currency) CurrencyView {
	return CurrencyView{Name: c.Name, Symbol: c.Symbol, Code: c.Code}
}

func writeError(r *http.Request, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, currencies.ErrInvalidCode), errors.Is(err, currencies.ErrInvalidName):
		problem(r, w, 400, "INVALID_CURRENCY", err.Error())
	case errors.Is(err, currencies.ErrNotFound):
		problem(r, w, 404, "CURRENCY_NOT_FOUND", "Currency not found.")
	case errors.Is(err, currencies.ErrConflict):
		problem(r, w, 409, "CURRENCY_CONFLICT", "Currency already exists or is referenced.")
	default:
		problem(r, w, 500, "INTERNAL_ERROR", "An unexpected error occurred.")
	}
}

func problem(r *http.Request, w http.ResponseWriter, status int, code, detail string) {
	api.WriteProblem(r.Context(), w, status, code, "about:blank", http.StatusText(status), detail)
}
