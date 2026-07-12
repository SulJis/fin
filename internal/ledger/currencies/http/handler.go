package http

import (
	"context"
	"net/http"

	"github.com/suljis/fin/internal/delivery/http/api"
	"github.com/suljis/fin/internal/ledger/currencies"
	"github.com/suljis/fin/internal/pagination"
)

type Service interface {
	List(context.Context, pagination.Page) (pagination.Result[currencies.CurrencyView], error)
}
type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/currencies", h.list())
}

type CurrencyView struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Code   string `json:"code"`
}

// CurrencyCollectionData exists only for Swagger, which does not render generic types.
type CurrencyCollectionData struct {
	Items      []CurrencyView `json:"items"`
	Pagination api.Pagination `json:"pagination"`
}
type CurrencyListResponse struct {
	Data CurrencyCollectionData `json:"data"`
}

// @Summary List currencies
// @Tags currencies
// @Produce json
// @Success 200 {object} CurrencyListResponse
// @Failure 500 {object} api.Problem
// @Router /currencies [get]
func (h *Handler) list() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := api.ParsePaginationQueryParams(r)
		list, err := h.service.List(r.Context(), page)
		if err != nil {
			api.WriteProblem(
				r.Context(), w, 500, "INTERNAL_ERROR", "about:blank",
				"Internal Server Error", "An unexpected error occurred.",
			)
			return
		}
		items := make([]CurrencyView, len(list.Items))
		for i, currency := range list.Items {
			items[i] = CurrencyView{Name: currency.Name, Symbol: currency.Symbol, Code: currency.Code}
		}
		api.OK(r.Context(), w, api.NewCollection(items, list.Page.Number, list.Page.Size, list.Total))
	}
}
