package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/delivery/http/api"
	"github.com/suljis/fin/internal/modules/accounts"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/money"
	"github.com/suljis/fin/internal/pagination"
)

type Commands interface {
	Create(context.Context, uuid.UUID, accounts.CreateInput) (uuid.UUID, error)
	Update(context.Context, uuid.UUID, uuid.UUID, accounts.UpdateInput) error
	Archive(context.Context, uuid.UUID, uuid.UUID) error
	Unarchive(context.Context, uuid.UUID, uuid.UUID) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}

type Queries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (accounts.AccountView, error)
	List(
		context.Context,
		uuid.UUID,
		accounts.Filter,
		pagination.Page,
	) (pagination.Result[accounts.AccountView], error)
}

type Handler struct {
	commands Commands
	queries  Queries
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/accounts", h.create())
	mux.HandleFunc("GET /api/v1/accounts", h.list())
	mux.HandleFunc("GET /api/v1/accounts/{uuid}", h.get())
	mux.HandleFunc("PATCH /api/v1/accounts/{uuid}", h.rename())
	mux.HandleFunc("POST /api/v1/accounts/{uuid}/archive", h.archive())
	mux.HandleFunc("POST /api/v1/accounts/{uuid}/unarchive", h.unarchive())
	mux.HandleFunc("DELETE /api/v1/accounts/{uuid}", h.delete())
}

type CreateAccountRequest struct {
	Name              string    `json:"name"`
	CurrencyCode      string    `json:"currency_code"`
	Type              string    `json:"type"`
	OpeningBalance    string    `json:"opening_balance"`
	OpeningBalanceAt  time.Time `json:"opening_balance_at"`
	IncludeInPosition *bool     `json:"include_in_position"`
}
type UpdateAccountRequest struct {
	Name              string `json:"name"`
	Type              string `json:"type"`
	OpeningBalance    string `json:"opening_balance"`
	IncludeInPosition *bool  `json:"include_in_position"`
}
type CurrencyView struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Code   string `json:"code"`
}
type AccountView struct {
	UUID                uuid.UUID     `json:"uuid"`
	Name                string        `json:"name"`
	Currency            CurrencyView  `json:"currency"`
	Type                accounts.Type `json:"type"`
	OpeningBalanceCents int64         `json:"opening_balance_cents"`
	OpeningBalanceAt    time.Time     `json:"opening_balance_at"`
	CurrentBalanceCents int64         `json:"current_balance_cents"`
	IncludeInPosition   bool          `json:"include_in_position"`
	Archived            bool          `json:"archived"`
	LastActivityAt      *time.Time    `json:"last_activity_at,omitempty"`
	TransactionCount    int           `json:"transaction_count"`
}
type AccountResponse struct {
	Data AccountView `json:"data"`
}

// AccountCollectionData exists only for Swagger, which does not render generic types.
type AccountCollectionData struct {
	Items      []AccountView  `json:"items"`
	Pagination api.Pagination `json:"pagination"`
}
type AccountListResponse struct {
	Data AccountCollectionData `json:"data"`
}

var (
	invalidRequest = api.Problem{
		Status: 400, Code: "INVALID_REQUEST_BODY",
		Type: "https://api.fin/errors/invalid-request-body", Title: "Invalid request body",
		Detail: "Request body must be valid JSON.",
	}
	invalidAccount = api.Problem{
		Status: 400, Code: "INVALID_ACCOUNT",
		Type: "https://api.fin/errors/invalid-account", Title: "Invalid account",
	}
	notFound = api.Problem{
		Status: 404, Code: "ACCOUNT_NOT_FOUND",
		Type: "https://api.fin/errors/account-not-found", Title: "Account not found",
		Detail: "The requested account could not be found.",
	}
	conflict = api.Problem{
		Status: 409, Code: "ACCOUNT_CONFLICT",
		Type: "https://api.fin/errors/account-conflict", Title: "Account conflict",
		Detail: "The account was modified by another request. Refresh and try again.",
	}
	internalError = api.Problem{
		Status: 500, Code: "INTERNAL_ERROR", Type: "about:blank",
		Title: "Internal Server Error", Detail: "An unexpected error occurred.",
	}
)

// @Summary Create account
// @Tags accounts
// @Accept json
// @Produce json
// @Param request body CreateAccountRequest true "Create account payload"
// @Success 201 {object} AccountResponse
// @Failure 400 {object} api.Problem
// @Failure 500 {object} api.Problem
// @Router /accounts [post]
func (h *Handler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := principal(r, w)
		if !ok {
			return
		}
		req, err := api.DecodeRequstBody[CreateAccountRequest](r)
		if err != nil {
			api.WriteErr(r.Context(), w, invalidRequest)
			return
		}
		cents, err := money.ParseSignedCents(req.OpeningBalance)
		if err != nil {
			writeError(r, w, err)
			return
		}
		include := true
		if req.IncludeInPosition != nil {
			include = *req.IncludeInPosition
		}
		id, err := h.commands.Create(
			r.Context(),
			userID,
			accounts.CreateInput{
				Name:                req.Name,
				CurrencyCode:        req.CurrencyCode,
				Type:                req.Type,
				OpeningBalanceCents: cents,
				OpeningBalanceAt:    req.OpeningBalanceAt,
				IncludeInPosition:   include,
			},
		)
		if err != nil {
			writeError(r, w, err)
			return
		}
		account, err := h.queries.Get(r.Context(), userID, id)
		if err != nil {
			writeError(r, w, err)
			return
		}
		w.Header().Set("Location", "/api/v1/accounts/"+id.String())
		api.Created(r.Context(), w, toAccount(account))
	}
}

// @Summary List accounts
// @Tags accounts
// @Produce json
// @Success 200 {object} AccountListResponse
// @Failure 500 {object} api.Problem
// @Router /accounts [get]
func (h *Handler) list() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := principal(r, w)
		if !ok {
			return
		}
		page := api.ParsePaginationQueryParams(r)
		list, err := h.queries.List(
			r.Context(),
			userID,
			accounts.Filter{Search: strings.TrimSpace(r.URL.Query().Get("q"))},
			page,
		)
		if err != nil {
			writeError(r, w, err)
			return
		}
		collection := api.NewCollection(
			toAccounts(list.Items), list.Page.Number, list.Page.Size, list.Total,
		)
		api.OK(r.Context(), w, collection)
	}
}

// @Summary Get account
// @Tags accounts
// @Produce json
// @Success 200 {object} AccountResponse
// @Failure 404 {object} api.Problem
// @Router /accounts/{uuid} [get]
func (h *Handler) get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, id, ok := ids(r, w)
		if !ok {
			return
		}
		account, err := h.queries.Get(r.Context(), userID, id)
		if err != nil {
			writeError(r, w, err)
			return
		}
		api.OK(r.Context(), w, toAccount(account))
	}
}

// @Summary Rename account
// @Tags accounts
// @Accept json
// @Param uuid path string true "Account UUID"
// @Param request body UpdateAccountRequest true "Rename account payload"
// @Success 204
// @Failure 400 {object} api.Problem
// @Failure 404 {object} api.Problem
// @Failure 409 {object} api.Problem
// @Failure 500 {object} api.Problem
// @Router /accounts/{uuid} [patch]
func (h *Handler) rename() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, id, ok := ids(r, w)
		if !ok {
			return
		}
		req, err := api.DecodeRequstBody[UpdateAccountRequest](r)
		if err != nil {
			api.WriteErr(r.Context(), w, invalidRequest)
			return
		}
		current, err := h.queries.Get(r.Context(), userID, id)
		if err != nil {
			writeError(r, w, err)
			return
		}
		accountType := string(current.Type)
		if req.Type != "" {
			accountType = req.Type
		}
		opening := current.OpeningBalanceCents
		if req.OpeningBalance != "" {
			opening, err = money.ParseSignedCents(req.OpeningBalance)
			if err != nil {
				writeError(r, w, err)
				return
			}
		}
		include := current.IncludeInPosition
		if req.IncludeInPosition != nil {
			include = *req.IncludeInPosition
		}
		if err = h.commands.Update(
			r.Context(),
			userID,
			id,
			accounts.UpdateInput{
				Name:                req.Name,
				Type:                accountType,
				OpeningBalanceCents: opening,
				IncludeInPosition:   include,
			},
		); err != nil {
			writeError(r, w, err)
			return
		}
		w.WriteHeader(204)
	}
}

// @Summary Archive account
// @Tags accounts
// @Param uuid path string true "Account UUID"
// @Success 204
// @Failure 404 {object} api.Problem
// @Failure 409 {object} api.Problem
// @Failure 500 {object} api.Problem
// @Router /accounts/{uuid}/archive [post]
func (h *Handler) archive() http.HandlerFunc {
	return h.mutate(h.commands.Archive)
}

// @Summary Unarchive account
// @Tags accounts
// @Param uuid path string true "Account UUID"
// @Success 204
// @Failure 404 {object} api.Problem
// @Failure 409 {object} api.Problem
// @Failure 500 {object} api.Problem
// @Router /accounts/{uuid}/unarchive [post]
func (h *Handler) unarchive() http.HandlerFunc {
	return h.mutate(h.commands.Unarchive)
}

// @Summary Delete account
// @Tags accounts
// @Param uuid path string true "Account UUID"
// @Success 204
// @Failure 404 {object} api.Problem
// @Failure 409 {object} api.Problem
// @Failure 500 {object} api.Problem
// @Router /accounts/{uuid} [delete]
func (h *Handler) delete() http.HandlerFunc {
	return h.mutate(h.commands.Delete)
}

func (h *Handler) mutate(fn func(context.Context, uuid.UUID, uuid.UUID) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, id, ok := ids(r, w)
		if !ok {
			return
		}
		if err := fn(r.Context(), userID, id); err != nil {
			writeError(r, w, err)
			return
		}
		w.WriteHeader(204)
	}
}

func principal(r *http.Request, w http.ResponseWriter) (uuid.UUID, bool) {
	p, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		problem := invalidAccount
		problem.Status = http.StatusUnauthorized
		problem.Code = "UNAUTHENTICATED"
		problem.Title = "Authentication required"
		problem.Detail = "Authentication is required."
		api.WriteErr(r.Context(), w, problem)
		return uuid.Nil, false
	}
	return p.UserID, true
}

func ids(r *http.Request, w http.ResponseWriter) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := principal(r, w)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, ok := parseID(r, w)
	return userID, id, ok
}

func parseID(r *http.Request, w http.ResponseWriter) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("uuid"))
	if err != nil {
		p := invalidAccount
		p.Detail = "uuid must be a valid UUID."
		api.WriteErr(r.Context(), w, p)
		return uuid.Nil, false
	}
	return id, true
}

func writeError(r *http.Request, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, accounts.ErrInvalidName),
		errors.Is(err, accounts.ErrInvalidCurrency),
		errors.Is(err, accounts.ErrInvalidType),
		errors.Is(err, accounts.ErrInvalidOpening),
		errors.Is(err, money.ErrInvalidSignedAmount):
		p := invalidAccount
		p.Detail = err.Error()
		api.WriteErr(r.Context(), w, p)
	case errors.Is(err, accounts.ErrCurrencyNotFound):
		p := invalidAccount
		p.Code = "INVALID_CURRENCY_CODE"
		p.Title = "Invalid currency code"
		p.Detail = "The requested currency is not supported."
		api.WriteErr(r.Context(), w, p)
	case errors.Is(err, accounts.ErrNotFound):
		api.WriteErr(r.Context(), w, notFound)
	case errors.Is(err, accounts.ErrConflict):
		api.WriteErr(r.Context(), w, conflict)
	default:
		api.WriteErr(r.Context(), w, internalError)
	}
}

func toAccount(account accounts.AccountView) AccountView {
	currency := account.Currency
	return AccountView{
		UUID:                account.UUID,
		Name:                account.Name,
		Type:                account.Type,
		OpeningBalanceCents: account.OpeningBalanceCents,
		OpeningBalanceAt:    account.OpeningBalanceAt,
		CurrentBalanceCents: account.CurrentBalanceCents,
		IncludeInPosition:   account.IncludeInPosition,
		Archived:            account.Archived,
		LastActivityAt:      account.LastActivityAt,
		TransactionCount:    account.TransactionCount,
		Currency: CurrencyView{
			Name: currency.Name, Symbol: currency.Symbol, Code: currency.Code,
		},
	}
}

func toAccounts(views []accounts.AccountView) []AccountView {
	items := make([]AccountView, len(views))
	for i, view := range views {
		items[i] = toAccount(view)
	}
	return items
}
