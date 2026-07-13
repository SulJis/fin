package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	accounts "github.com/suljis/fin/internal/modules/accounts/queries"
	categories "github.com/suljis/fin/internal/modules/categories/queries"
	identity "github.com/suljis/fin/internal/modules/identity/queries"
	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/money"
	"github.com/suljis/fin/internal/pagination"
)

const pageSize = 10

type Commands interface {
	Create(context.Context, uuid.UUID, transactions.Input) (uuid.UUID, error)
	Update(context.Context, uuid.UUID, uuid.UUID, transactions.Input) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}
type Queries interface {
	List(context.Context, uuid.UUID, transactions.Filter, pagination.Page) (pagination.Result[transactions.View], error)
}
type AccountQueries interface {
	List(context.Context, pagination.Page) (pagination.Result[accounts.AccountView], error)
}
type CategoryQueries interface {
	List(context.Context, uuid.UUID, pagination.Page) (pagination.Result[categories.Category], error)
}
type Handler struct {
	commands   Commands
	queries    Queries
	accounts   AccountQueries
	categories CategoryQueries
}
type (
	formData struct{ AccountID, CategoryID, Type, Amount, OccurredAt, Description string }
	pageData struct {
		Transactions                                                    []transactions.View
		Accounts                                                        []accounts.AccountView
		Categories                                                      []categories.Category
		Form                                                            formData
		Error                                                           string
		FilterAccount, FilterCategory, FilterType, FilterFrom, FilterTo string
		Page                                                            int
		PreviousURL, NextURL                                            string
	}
	queryResult[T any] struct {
		value T
		err   error
	}
)

func NewHandler(commands Commands, queries Queries, accountQueries AccountQueries, categoryQueries CategoryQueries) *Handler {
	return &Handler{commands: commands, queries: queries, accounts: accountQueries, categories: categoryQueries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /transactions", h.list)
	mux.HandleFunc("POST /transactions", h.create)
	mux.HandleFunc("POST /transactions/{uuid}/update", h.update)
	mux.HandleFunc("POST /transactions/{uuid}/delete", h.delete)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	h.show(w, r, formData{OccurredAt: time.Now().Format("2006-01-02T15:04")}, "", 200)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, 401, "Authentication required.")
		return
	}
	form := readForm(r)
	input, err := parseInput(form)
	if err == nil {
		_, err = h.commands.Create(r.Context(), userID, input)
	}
	if err != nil {
		h.failure(w, r, form, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Transaction not found.")
		return
	}
	form := readForm(r)
	input, err := parseInput(form)
	if err == nil {
		err = h.commands.Update(r.Context(), userID, id, input)
	}
	if err != nil {
		h.failure(w, r, formData{OccurredAt: time.Now().Format("2006-01-02T15:04")}, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Transaction not found.")
		return
	}
	if err := h.commands.Delete(r.Context(), userID, id); err != nil {
		h.failure(w, r, formData{}, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) show(w http.ResponseWriter, r *http.Request, form formData, message string, status int) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, 401, "Authentication required.")
		return
	}
	filter, err := parseFilter(r.URL.Query())
	if err != nil {
		h.status(w, r, 400, err.Error())
		return
	}
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(number, pageSize)
	transactionsResult := make(chan queryResult[pagination.Result[transactions.View]], 1)
	accountsResult := make(chan queryResult[pagination.Result[accounts.AccountView]], 1)
	categoriesResult := make(chan queryResult[pagination.Result[categories.Category]], 1)
	go func() {
		value, queryErr := h.queries.List(r.Context(), userID, filter, page)
		transactionsResult <- queryResult[pagination.Result[transactions.View]]{value, queryErr}
	}()
	go func() {
		value, queryErr := h.accounts.List(r.Context(), pagination.New(1, pagination.MaxPageSize))
		accountsResult <- queryResult[pagination.Result[accounts.AccountView]]{value, queryErr}
	}()
	go func() {
		value, queryErr := h.categories.List(r.Context(), userID, pagination.New(1, pagination.MaxPageSize))
		categoriesResult <- queryResult[pagination.Result[categories.Category]]{value, queryErr}
	}()
	transactionQuery, accountQuery, categoryQuery := <-transactionsResult, <-accountsResult, <-categoriesResult
	if transactionQuery.err != nil || accountQuery.err != nil || categoryQuery.err != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	list, accountList, categoryList := transactionQuery.value, accountQuery.value, categoryQuery.value
	data := pageData{
		Transactions: list.Items, Accounts: accountList.Items, Categories: categoryList.Items, Form: form, Error: message,
		FilterAccount: r.URL.Query().Get("account_id"), FilterCategory: r.URL.Query().Get("category_id"), FilterType: r.URL.Query().Get("type"), FilterFrom: r.URL.Query().Get("occurred_from"), FilterTo: r.URL.Query().Get("occurred_to"), Page: page.Number,
	}
	if page.Number > 1 {
		data.PreviousURL = pageURL(r.URL.Query(), page.Number-1)
	}
	if page.Offset()+len(list.Items) < list.Total {
		data.NextURL = pageURL(r.URL.Query(), page.Number+1)
	}
	component := templ.Component(transactionsPage(data))
	if r.Header.Get("HX-Request") == "true" {
		component = transactionsContent(data)
	}
	render(w, r, status, component)
}

func (h *Handler) failure(w http.ResponseWriter, r *http.Request, form formData, err error) {
	if errors.Is(err, transactions.ErrNotFound) {
		h.status(w, r, 404, "Transaction not found.")
		return
	}
	if !errors.Is(err, transactions.ErrInvalidInput) && !errors.Is(err, transactions.ErrInvalidType) && !errors.Is(err, transactions.ErrCategoryType) && !errors.Is(err, transactions.ErrAccountNotFound) && !errors.Is(err, transactions.ErrCategoryNotFound) && !errors.Is(err, money.ErrInvalidAmount) {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	h.show(w, r, form, err.Error(), 422)
}

func (h *Handler) success(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, "/transactions", http.StatusSeeOther)
		return
	}
	h.show(w, r, formData{OccurredAt: time.Now().Format("2006-01-02T15:04")}, "", 200)
}

func readForm(r *http.Request) formData {
	return formData{AccountID: r.FormValue("account_id"), CategoryID: r.FormValue("category_id"), Type: r.FormValue("type"), Amount: r.FormValue("amount"), OccurredAt: r.FormValue("occurred_at"), Description: r.FormValue("description")}
}

func parseInput(form formData) (transactions.Input, error) {
	accountID, err := uuid.Parse(form.AccountID)
	if err != nil {
		return transactions.Input{}, transactions.ErrInvalidInput
	}
	categoryID, err := uuid.Parse(form.CategoryID)
	if err != nil {
		return transactions.Input{}, transactions.ErrInvalidInput
	}
	occurredAt, err := time.ParseInLocation("2006-01-02T15:04", form.OccurredAt, time.UTC)
	if err != nil {
		return transactions.Input{}, transactions.ErrInvalidInput
	}
	return transactions.Input{AccountID: accountID, CategoryID: categoryID, Type: form.Type, Amount: form.Amount, OccurredAt: occurredAt, Description: form.Description}, nil
}

func parseFilter(values url.Values) (transactions.Filter, error) {
	var filter transactions.Filter
	if value := values.Get("account_id"); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return filter, errors.New("invalid account filter")
		}
		filter.AccountID = &id
	}
	if value := values.Get("category_id"); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return filter, errors.New("invalid category filter")
		}
		filter.CategoryID = &id
	}
	if value := values.Get("type"); value != "" {
		t, err := transactions.ParseType(value)
		if err != nil {
			return filter, err
		}
		filter.Type = t
	}
	if value := values.Get("occurred_from"); value != "" {
		date, err := time.Parse("2006-01-02", value)
		if err != nil {
			return filter, errors.New("invalid from date")
		}
		filter.From = &date
	}
	if value := values.Get("occurred_to"); value != "" {
		date, err := time.Parse("2006-01-02", value)
		if err != nil {
			return filter, errors.New("invalid to date")
		}
		date = date.Add(24*time.Hour - time.Nanosecond)
		filter.To = &date
	}
	return filter, nil
}

func pageURL(values url.Values, page int) string {
	copyValues := url.Values{}
	for key, list := range values {
		copyValues[key] = append([]string(nil), list...)
	}
	copyValues.Set("page", strconv.Itoa(page))
	return "/transactions?" + copyValues.Encode()
}
func amount(cents int64) string       { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }
func occurred(value time.Time) string { return value.UTC().Format("2006-01-02T15:04") }
func principal(r *http.Request) (uuid.UUID, bool) {
	p, ok := identity.PrincipalFromContext(r.Context())
	return p.UserID, ok
}

func ids(r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := principal(r)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("uuid"))
	return userID, id, err == nil
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request, status int, message string) {
	render(w, r, status, statusPage(status, message))
}

func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}
