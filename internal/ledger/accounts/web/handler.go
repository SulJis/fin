package web

import (
	"context"
	_ "embed"
	"errors"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"github.com/suljis/fin/internal/ledger/accounts"
	"github.com/suljis/fin/internal/ledger/currencies"
	"github.com/suljis/fin/internal/pagination"
)

const pageSize = 10

//go:embed assets/htmx.min.js
var htmx []byte

type CommandService interface {
	Create(context.Context, string, string) (uuid.UUID, error)
	Rename(context.Context, uuid.UUID, string) error
	Archive(context.Context, uuid.UUID) error
	Unarchive(context.Context, uuid.UUID) error
	Delete(context.Context, uuid.UUID) error
}

type AccountQueries interface {
	Get(context.Context, uuid.UUID) (accounts.AccountView, error)
	List(context.Context, pagination.Page) (pagination.Result[accounts.AccountView], error)
}

type CurrencyQueries interface {
	List(context.Context, pagination.Page) (pagination.Result[currencies.CurrencyView], error)
}

type Handler struct {
	commands   CommandService
	accounts   AccountQueries
	currencies CurrencyQueries
}

type accountsPageData struct {
	Accounts     []accounts.AccountView
	Currencies   []currencies.CurrencyView
	Name         string
	CurrencyCode string
	FormError    string
	Page         int
	HasNext      bool
}

type accountPageData struct {
	Account   accounts.AccountView
	Name      string
	FormError string
}

func NewHandler(
	commands CommandService,
	accountQueries AccountQueries,
	currencyQueries CurrencyQueries,
) *Handler {
	return &Handler{commands: commands, accounts: accountQueries, currencies: currencyQueries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /app/assets/htmx.min.js", h.asset)
	mux.HandleFunc("GET /app/accounts", h.list)
	mux.HandleFunc("POST /app/accounts", h.create)
	mux.HandleFunc("GET /app/accounts/{uuid}", h.get)
	mux.HandleFunc("POST /app/accounts/{uuid}/rename", h.rename)
	mux.HandleFunc("POST /app/accounts/{uuid}/archive", h.archive)
	mux.HandleFunc("POST /app/accounts/{uuid}/unarchive", h.unarchive)
	mux.HandleFunc("POST /app/accounts/{uuid}/delete", h.delete)
}

func (h *Handler) asset(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(htmx)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	data, err := h.listData(r, "", "", "")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if isHTMX(r) {
		render(w, r, http.StatusOK, accountList(data))
		return
	}
	render(w, r, http.StatusOK, accountsPage(data))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	name, currencyCode := r.FormValue("name"), r.FormValue("currency_code")
	_, err := h.commands.Create(r.Context(), name, currencyCode)
	if err != nil {
		if isValidationError(err) {
			data, dataErr := h.listData(r, name, currencyCode, validationMessage(err))
			if dataErr != nil {
				h.writeError(w, r, dataErr)
				return
			}
			component := templ.Component(accountsPage(data))
			if isHTMX(r) {
				component = accountsContent(data)
			}
			render(w, r, http.StatusUnprocessableEntity, component)
			return
		}
		h.writeError(w, r, err)
		return
	}
	if !isHTMX(r) {
		http.Redirect(w, r, "/app/accounts", http.StatusSeeOther)
		return
	}
	data, err := h.listData(r, "", "", "")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, accountsContent(data))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}
	account, err := h.accounts.Get(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	data := accountPageData{Account: account, Name: account.Name}
	if isHTMX(r) {
		render(w, r, http.StatusOK, accountContent(data))
		return
	}
	render(w, r, http.StatusOK, accountPage(data))
}

func (h *Handler) rename(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}
	name := r.FormValue("name")
	if err := h.commands.Rename(r.Context(), id, name); err != nil {
		if isValidationError(err) {
			account, getErr := h.accounts.Get(r.Context(), id)
			if getErr != nil {
				h.writeError(w, r, getErr)
				return
			}
			data := accountPageData{Account: account, Name: name, FormError: validationMessage(err)}
			component := templ.Component(accountPage(data))
			if isHTMX(r) {
				component = accountContent(data)
			}
			render(w, r, http.StatusUnprocessableEntity, component)
			return
		}
		h.writeError(w, r, err)
		return
	}
	h.renderMutation(w, r, id)
}

func (h *Handler) archive(w http.ResponseWriter, r *http.Request) {
	h.changeArchive(w, r, h.commands.Archive)
}

func (h *Handler) unarchive(w http.ResponseWriter, r *http.Request) {
	h.changeArchive(w, r, h.commands.Unarchive)
}

func (h *Handler) changeArchive(
	w http.ResponseWriter,
	r *http.Request,
	change func(context.Context, uuid.UUID) error,
) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}
	if err := change(r.Context(), id); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.renderMutation(w, r, id)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}
	if err := h.commands.Delete(r.Context(), id); err != nil {
		h.writeError(w, r, err)
		return
	}
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", "/app/accounts")
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, "/app/accounts", http.StatusSeeOther)
}

func (h *Handler) renderMutation(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/app/accounts/"+id.String(), http.StatusSeeOther)
		return
	}
	account, err := h.accounts.Get(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, accountContent(accountPageData{Account: account, Name: account.Name}))
}

func (h *Handler) listData(
	r *http.Request,
	name, currencyCode, formError string,
) (accountsPageData, error) {
	pageNumber, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(pageNumber, pageSize)
	accountList, err := h.accounts.List(r.Context(), page)
	if err != nil {
		return accountsPageData{}, err
	}
	currencyList, err := h.currencies.List(
		r.Context(), pagination.New(1, pagination.MaxPageSize),
	)
	if err != nil {
		return accountsPageData{}, err
	}
	return accountsPageData{
		Accounts: accountList.Items, Currencies: currencyList.Items,
		Name: name, CurrencyCode: currencyCode, FormError: formError,
		Page:    accountList.Page.Number,
		HasNext: accountList.Page.Offset()+len(accountList.Items) < accountList.Total,
	}, nil
}

func (h *Handler) parseID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("uuid"))
	if err != nil {
		h.writeStatus(w, r, http.StatusNotFound, "Account not found.")
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, accounts.ErrNotFound):
		h.writeStatus(w, r, http.StatusNotFound, "Account not found.")
	case errors.Is(err, accounts.ErrConflict):
		h.writeStatus(w, r, http.StatusConflict, "The account changed. Refresh and try again.")
	default:
		h.writeStatus(w, r, http.StatusInternalServerError, "An unexpected error occurred.")
	}
}

func (h *Handler) writeStatus(
	w http.ResponseWriter,
	r *http.Request,
	statusCode int,
	message string,
) {
	component := templ.Component(errorPage(statusCode, message))
	if isHTMX(r) {
		component = errorContent(statusCode, message)
	}
	render(w, r, statusCode, component)
}

func render(w http.ResponseWriter, r *http.Request, statusCode int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = component.Render(r.Context(), w)
}

func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

func isValidationError(err error) bool {
	return errors.Is(err, accounts.ErrInvalidName) || errors.Is(err, accounts.ErrInvalidCurrency) ||
		errors.Is(err, accounts.ErrCurrencyNotFound)
}

func validationMessage(err error) string {
	switch {
	case errors.Is(err, accounts.ErrInvalidName):
		return "Enter an account name."
	case errors.Is(err, accounts.ErrInvalidCurrency), errors.Is(err, accounts.ErrCurrencyNotFound):
		return "Select a valid currency."
	default:
		return "Check the account details."
	}
}

func status(archived bool) string {
	if archived {
		return "Archived"
	}
	return "Active"
}
