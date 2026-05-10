package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/suljis/fin/internal/delivery/http/api"
	httpview "github.com/suljis/fin/internal/delivery/http/view"
	currencyQuery "github.com/suljis/fin/internal/query/currency"
)

type CurrenciesHandler struct {
	queryHandler *currencyQuery.QueryHandler
}

type CurrenciesDependencies interface {
	CurrencyQueryHandler() *currencyQuery.QueryHandler
}

func NewCurrenciesHandler(deps CurrenciesDependencies) *CurrenciesHandler {
	return &CurrenciesHandler{
		queryHandler: deps.CurrencyQueryHandler(),
	}
}

type ListCurrenciesRequest struct {
	Page     int `json:"page" example:"1"`
	PageSize int `json:"page_size" example:"20"`
}

// ListCurrencies returns a paginated list of currencies.
//
// @Summary      List currencies
// @Description  Returns a paginated list of supported currencies.
// @Tags         currencies
// @Produce      json
// @Param        page query int false "Page number" minimum(1)
// @Param        page_size query int false "Items per page" minimum(1)
// @Success      200  {object}  view.CurrencyList  "Currencies retrieved successfully"
// @Failure      500  {object}  api.Problem             "Error message"
// @Router       /currencies [get]
func (h *CurrenciesHandler) HandleList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		page, pageSize := api.ParsePaginationQueryParams(r)
		query := currencyQuery.ListCurrenciesQuery{
			Page:     page,
			PageSize: pageSize,
		}
		result, err := h.queryHandler.ListCurrencies(
			context.Background(),
			query,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		response := httpview.CurrencyListFromReadModel(result)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
