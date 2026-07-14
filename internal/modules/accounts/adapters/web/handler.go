package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
	currencies "github.com/suljis/fin/internal/modules/currencies/queries"
	"github.com/suljis/fin/internal/pagination"
)

const pageSize = 10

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
	Accounts []accounts.AccountView
	Page     int
	HasNext  bool
}

type accountPageData struct {
	Account accounts.AccountView
}

type accountFormData struct {
	Title, Intro, Action, SubmitLabel string
	AccountID, Name, CurrencyCode     string
	Origin, Target, Error             string
	Currencies                        []currencies.CurrencyView
	Edit                              bool
}

func NewHandler(
	commands CommandService,
	accountQueries AccountQueries,
	currencyQueries CurrencyQueries,
) *Handler {
	return &Handler{commands: commands, accounts: accountQueries, currencies: currencyQueries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /accounts", h.list)
	mux.HandleFunc("GET /accounts/new", h.newForm)
	mux.HandleFunc("POST /accounts", h.create)
	mux.HandleFunc("GET /accounts/{uuid}", h.get)
	mux.HandleFunc("GET /accounts/{uuid}/edit", h.editForm)
	mux.HandleFunc("POST /accounts/{uuid}/rename", h.rename)
	mux.HandleFunc("POST /accounts/{uuid}/archive", h.archive)
	mux.HandleFunc("POST /accounts/{uuid}/unarchive", h.unarchive)
	mux.HandleFunc("POST /accounts/{uuid}/delete", h.delete)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	data, err := h.listData(r)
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

func (h *Handler) newForm(w http.ResponseWriter, r *http.Request) {
	data, err := h.newAccountForm(r.Context())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.renderAccountForm(w, r, http.StatusOK, data, false)
}

func (h *Handler) editForm(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}
	account, err := h.accounts.Get(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.renderAccountForm(w, r, http.StatusOK, editAccountForm(account, normalizedOrigin(r.URL.Query().Get("origin"))), false)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	name, currencyCode := r.FormValue("name"), r.FormValue("currency_code")
	_, err := h.commands.Create(r.Context(), name, currencyCode)
	if err != nil {
		if isValidationError(err) {
			data, dataErr := h.newAccountForm(r.Context())
			if dataErr != nil {
				h.writeError(w, r, dataErr)
				return
			}
			data.Name, data.CurrencyCode, data.Error = name, currencyCode, validationMessage(err)
			h.renderAccountForm(w, r, http.StatusUnprocessableEntity, data, true)
			return
		}
		h.writeError(w, r, err)
		return
	}
	if !isHTMX(r) {
		http.Redirect(w, r, "/accounts", http.StatusSeeOther)
		return
	}
	data, err := h.listData(r)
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
	data := accountPageData{Account: account}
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
	origin := normalizedOrigin(r.FormValue("origin"))
	if err := h.commands.Rename(r.Context(), id, name); err != nil {
		if isValidationError(err) {
			account, getErr := h.accounts.Get(r.Context(), id)
			if getErr != nil {
				h.writeError(w, r, getErr)
				return
			}
			data := editAccountForm(account, origin)
			data.Name, data.Error = name, validationMessage(err)
			h.renderAccountForm(w, r, http.StatusUnprocessableEntity, data, true)
			return
		}
		h.writeError(w, r, err)
		return
	}
	h.renderRenameSuccess(w, r, id, origin)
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
		w.Header().Set("HX-Redirect", "/accounts")
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func (h *Handler) renderMutation(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/accounts/"+id.String(), http.StatusSeeOther)
		return
	}
	account, err := h.accounts.Get(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, accountContent(accountPageData{Account: account}))
}

func (h *Handler) renderRenameSuccess(w http.ResponseWriter, r *http.Request, id uuid.UUID, origin string) {
	if !isHTMX(r) {
		if origin == "detail" {
			http.Redirect(w, r, "/accounts/"+id.String(), http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/accounts", http.StatusSeeOther)
		}
		return
	}
	if origin == "detail" {
		account, err := h.accounts.Get(r.Context(), id)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		render(w, r, http.StatusOK, accountContent(accountPageData{Account: account}))
		return
	}
	data, err := h.listData(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, accountsContent(data))
}

func (h *Handler) newAccountForm(ctx context.Context) (accountFormData, error) {
	list, err := h.currencies.List(ctx, pagination.New(1, pagination.MaxPageSize))
	if err != nil {
		return accountFormData{}, err
	}
	data := accountFormData{
		Title: "Add account", Intro: "Name the place where money is held and choose its permanent currency.",
		Action: "/accounts", SubmitLabel: "Add account", Origin: "list", Target: "#accounts-content",
		Currencies: list.Items,
	}
	if len(list.Items) == 1 {
		data.CurrencyCode = list.Items[0].Code
	}
	return data, nil
}

func editAccountForm(account accounts.AccountView, origin string) accountFormData {
	target := "#accounts-content"
	if origin == "detail" {
		target = "#account-content"
	}
	return accountFormData{
		Title: "Rename account", Intro: "Use a short, recognizable name that scans well in the ledger.",
		Action: "/accounts/" + account.UUID.String() + "/rename", SubmitLabel: "Save name",
		AccountID: account.UUID.String(), Name: account.Name, CurrencyCode: account.Currency.Code,
		Origin: origin, Target: target, Edit: true,
	}
}

func (h *Handler) renderAccountForm(w http.ResponseWriter, r *http.Request, status int, data accountFormData, retarget bool) {
	component := templ.Component(accountFormPage(data))
	if isHTMX(r) {
		component = accountForm(data)
		if retarget {
			w.Header().Set("HX-Retarget", "#form-drawer-content")
			w.Header().Set("HX-Reswap", "innerHTML")
		}
	}
	render(w, r, status, component)
}

func normalizedOrigin(value string) string {
	if value == "detail" {
		return "detail"
	}
	return "list"
}

func (h *Handler) listData(r *http.Request) (accountsPageData, error) {
	pageNumber, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(pageNumber, pageSize)
	accountList, err := h.accounts.List(r.Context(), page)
	if err != nil {
		return accountsPageData{}, err
	}
	return accountsPageData{
		Accounts: accountList.Items, Page: accountList.Page.Number,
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

func accountPageURL(show bool, page int) string {
	if !show {
		return ""
	}
	return fmt.Sprintf("/accounts?page=%d", page)
}
