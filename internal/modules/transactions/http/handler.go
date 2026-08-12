package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/delivery/http/api"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/money"
	"github.com/suljis/fin/internal/pagination"
)

type Commands interface {
	Create(context.Context, uuid.UUID, transactions.Input) (uuid.UUID, error)
	Update(context.Context, uuid.UUID, uuid.UUID, transactions.Input) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}
type Queries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (transactions.View, error)
	List(
		context.Context,
		uuid.UUID,
		transactions.Filter,
		pagination.Page,
	) (pagination.Result[transactions.View], error)
}
type Handler struct {
	commands Commands
	queries  Queries
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/transactions", h.create)
	mux.HandleFunc("GET /api/v1/transactions", h.list)
	mux.HandleFunc("GET /api/v1/transactions/{uuid}", h.get)
	mux.HandleFunc("PATCH /api/v1/transactions/{uuid}", h.update)
	mux.HandleFunc("DELETE /api/v1/transactions/{uuid}", h.delete)
}

type request struct {
	AccountID   uuid.UUID `json:"account_id"`
	CategoryID  uuid.UUID `json:"category_id"`
	Type        string    `json:"type"`
	Amount      string    `json:"amount"`
	OccurredAt  time.Time `json:"occurred_at"`
	Description string    `json:"description"`
}
type view struct {
	ID             uuid.UUID         `json:"id"`
	Type           transactions.Type `json:"type"`
	AccountID      uuid.UUID         `json:"account_id"`
	AccountName    string            `json:"account_name"`
	CategoryID     uuid.UUID         `json:"category_id"`
	CategoryName   string            `json:"category_name"`
	AmountCents    int64             `json:"amount_cents"`
	Amount         string            `json:"amount"`
	CurrencyCode   string            `json:"currency_code"`
	CurrencyName   string            `json:"currency_name"`
	CurrencySymbol string            `json:"currency_symbol"`
	OccurredAt     time.Time         `json:"occurred_at"`
	Description    string            `json:"description,omitempty"`
}

// create godoc
// @Summary Create income or expense transaction
// @Tags transactions
// @Router /transactions [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	user, ok := principal(r, w)
	if !ok {
		return
	}
	req, err := api.DecodeRequstBody[request](r)
	if err != nil {
		problem(r, w, 400, "INVALID_REQUEST", "Invalid request.")
		return
	}
	id, err := h.commands.Create(r.Context(), user, input(req))
	if err != nil {
		writeError(r, w, err)
		return
	}
	item, err := h.queries.Get(r.Context(), user, id)
	if err != nil {
		writeError(r, w, err)
		return
	}
	w.Header().Set("Location", "/api/v1/transactions/"+id.String())
	api.Created(r.Context(), w, toView(item))
}

// list godoc
// @Summary List and filter transactions
// @Tags transactions
// @Router /transactions [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, ok := principal(r, w)
	if !ok {
		return
	}
	filter, err := parseFilter(r)
	if err != nil {
		problem(r, w, 400, "INVALID_FILTER", err.Error())
		return
	}
	list, err := h.queries.List(r.Context(), user, filter, api.ParsePaginationQueryParams(r))
	if err != nil {
		writeError(r, w, err)
		return
	}
	items := make([]view, len(list.Items))
	for i, item := range list.Items {
		items[i] = toView(item)
	}
	api.OK(r.Context(), w, api.NewCollection(items, list.Page.Number, list.Page.Size, list.Total))
}

// get godoc
// @Summary Get transaction
// @Tags transactions
// @Router /transactions/{uuid} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	user, id, ok := ids(r, w)
	if !ok {
		return
	}
	item, err := h.queries.Get(r.Context(), user, id)
	if err != nil {
		writeError(r, w, err)
		return
	}
	api.OK(r.Context(), w, toView(item))
}

// update godoc
// @Summary Update transaction
// @Tags transactions
// @Router /transactions/{uuid} [patch]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	user, id, ok := ids(r, w)
	if !ok {
		return
	}
	req, err := api.DecodeRequstBody[request](r)
	if err != nil {
		problem(r, w, 400, "INVALID_REQUEST", "Invalid request.")
		return
	}
	if err = h.commands.Update(r.Context(), user, id, input(req)); err != nil {
		writeError(r, w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// delete godoc
// @Summary Delete transaction
// @Tags transactions
// @Router /transactions/{uuid} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	user, id, ok := ids(r, w)
	if !ok {
		return
	}
	if err := h.commands.Delete(r.Context(), user, id); err != nil {
		writeError(r, w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func input(r request) transactions.Input {
	return transactions.Input{
		AccountID:   r.AccountID,
		CategoryID:  r.CategoryID,
		Type:        r.Type,
		Amount:      r.Amount,
		OccurredAt:  r.OccurredAt,
		Description: r.Description,
	}
}

func toView(t transactions.View) view {
	amount, _ := money.New(t.AmountCents, t.CurrencyCode)
	return view{
		ID:             t.ID,
		Type:           t.Type,
		AccountID:      t.AccountID,
		AccountName:    t.AccountName,
		CategoryID:     t.CategoryID,
		CategoryName:   t.CategoryName,
		AmountCents:    t.AmountCents,
		Amount:         amount.String(),
		CurrencyCode:   t.CurrencyCode,
		CurrencyName:   t.CurrencyName,
		CurrencySymbol: t.CurrencySymbol,
		OccurredAt:     t.OccurredAt,
		Description:    t.Description,
	}
}

func parseFilter(r *http.Request) (transactions.Filter, error) {
	q := r.URL.Query()
	var f transactions.Filter
	var err error
	if v := q.Get("account_id"); v != "" {
		id, e := uuid.Parse(v)
		if e != nil {
			return f, errors.New("invalid account_id")
		}
		f.AccountID = &id
	}
	if v := q.Get("category_id"); v != "" {
		id, e := uuid.Parse(v)
		if e != nil {
			return f, errors.New("invalid category_id")
		}
		f.CategoryID = &id
	}
	if v := q.Get("type"); v != "" {
		f.Type, err = transactions.ParseType(v)
		if err != nil {
			return f, err
		}
	}
	if v := q.Get("occurred_from"); v != "" {
		t, e := time.Parse(time.RFC3339, v)
		if e != nil {
			return f, errors.New("invalid occurred_from")
		}
		f.From = &t
	}
	if v := q.Get("occurred_to"); v != "" {
		t, e := time.Parse(time.RFC3339, v)
		if e != nil {
			return f, errors.New("invalid occurred_to")
		}
		f.To = &t
	}
	return f, nil
}

func principal(r *http.Request, w http.ResponseWriter) (uuid.UUID, bool) {
	p, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		problem(r, w, 401, "UNAUTHENTICATED", "Authentication required.")
		return uuid.Nil, false
	}
	return p.UserID, true
}

func ids(r *http.Request, w http.ResponseWriter) (uuid.UUID, uuid.UUID, bool) {
	user, ok := principal(r, w)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("uuid"))
	if err != nil {
		problem(r, w, 400, "INVALID_TRANSACTION", "Invalid transaction ID.")
		return uuid.Nil, uuid.Nil, false
	}
	return user, id, true
}

func writeError(r *http.Request, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, transactions.ErrInvalidInput),
		errors.Is(err, transactions.ErrInvalidType),
		errors.Is(err, transactions.ErrCategoryType),
		errors.Is(err, transactions.ErrBeforeAccountOpening),
		errors.Is(err, transactions.ErrAccountArchived),
		errors.Is(err, money.ErrInvalidAmount):
		problem(r, w, 400, "INVALID_TRANSACTION", err.Error())
	case errors.Is(err, transactions.ErrAccountNotFound),
		errors.Is(err, transactions.ErrCategoryNotFound):
		problem(r, w, 400, "INVALID_REFERENCE", err.Error())
	case errors.Is(err, transactions.ErrNotFound):
		problem(r, w, 404, "TRANSACTION_NOT_FOUND", "Transaction not found.")
	default:
		problem(r, w, 500, "INTERNAL_ERROR", "An unexpected error occurred.")
	}
}

func problem(r *http.Request, w http.ResponseWriter, status int, code, detail string) {
	api.WriteProblem(r.Context(), w, status, code, "about:blank", http.StatusText(status), detail)
}
