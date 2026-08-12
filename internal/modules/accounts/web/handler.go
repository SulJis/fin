package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"github.com/suljis/fin/internal/currency"
	"github.com/suljis/fin/internal/modules/accounts"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/money"
	"github.com/suljis/fin/internal/pagination"
)

const (
	pageSize         = 10
	activityPageSize = 25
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
	Position(context.Context, uuid.UUID) ([]accounts.CurrencyPosition, error)
}

type TransactionQueries interface {
	ListAccountActivity(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		pagination.Page,
	) (pagination.Result[transactions.View], error)
}

type CurrencyQueries interface {
	List(context.Context, pagination.Page) (pagination.Result[currency.View], error)
}

type Handler struct {
	commands           Commands
	queries            Queries
	transactionQueries TransactionQueries
	currencyQueries    CurrencyQueries
}

type accountsPageData struct {
	Accounts              []accounts.AccountView
	Groups                []accountGroup
	Position              []accounts.CurrencyPosition
	Search                string
	Page, Total, From, To int
	PreviousURL, NextURL  string
}

type accountGroup struct {
	Currency accounts.CurrencyView
	Accounts []accounts.AccountView
}

type accountPageData struct {
	Account                                               accounts.AccountView
	Activity                                              []transactions.View
	ActivityPage, ActivityTotal, ActivityFrom, ActivityTo int
	PreviousURL, NextURL                                  string
}

type accountFormData struct {
	Title, Intro, Action, SubmitLabel      string
	AccountID, Name, CurrencyCode, Type    string
	OpeningBalance, OpeningDate, OpeningAt string
	Origin, Target, Error                  string
	Currencies                             []currency.View
	IncludeInPosition, Edit                bool
}

type queryResult[T any] struct {
	value T
	err   error
}

func NewHandler(
	commands Commands,
	queries Queries,
	transactionQueries TransactionQueries,
	currencyQueries CurrencyQueries,
) *Handler {
	return &Handler{
		commands:           commands,
		queries:            queries,
		transactionQueries: transactionQueries,
		currencyQueries:    currencyQueries,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /accounts", h.list)
	mux.HandleFunc("GET /accounts/new", h.newForm)
	mux.HandleFunc("POST /accounts", h.create)
	mux.HandleFunc("GET /accounts/{uuid}", h.get)
	mux.HandleFunc("GET /accounts/{uuid}/edit", h.editForm)
	mux.HandleFunc("POST /accounts/{uuid}/rename", h.update)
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
		render(w, r, http.StatusOK, accountsContent(data))
		return
	}
	render(w, r, http.StatusOK, accountsPage(data))
}

func (h *Handler) newForm(w http.ResponseWriter, r *http.Request) {
	if _, ok := principal(r); !ok {
		h.writeStatus(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	data, err := h.newAccountForm(r.Context())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.renderAccountForm(w, r, http.StatusOK, data, false)
}

func (h *Handler) editForm(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	account, err := h.queries.Get(r.Context(), userID, id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.renderAccountForm(
		w,
		r,
		http.StatusOK,
		editAccountForm(account, normalizedOrigin(r.URL.Query().Get("origin"))),
		false,
	)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.writeStatus(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	input, form, err := accountCreateInputFromRequest(r)
	if err == nil {
		_, err = h.commands.Create(r.Context(), userID, input)
	}
	if err != nil {
		if isValidationError(err) {
			data, dataErr := h.newAccountForm(r.Context())
			if dataErr != nil {
				h.writeError(w, r, dataErr)
				return
			}
			applySubmittedForm(&data, form)
			data.Error = validationMessage(err)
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
	userID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	data, err := h.detailData(r.Context(), userID, id, r.URL.Query())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if isHTMX(r) {
		render(w, r, http.StatusOK, accountContent(data))
		return
	}
	render(w, r, http.StatusOK, accountPage(data))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	input, submitted, err := accountUpdateInputFromRequest(r)
	origin := normalizedOrigin(r.FormValue("origin"))
	if err == nil {
		err = h.commands.Update(r.Context(), userID, id, input)
	}
	if err != nil {
		if isValidationError(err) {
			account, getErr := h.queries.Get(r.Context(), userID, id)
			if getErr != nil {
				h.writeError(w, r, getErr)
				return
			}
			data := editAccountForm(account, origin)
			applySubmittedForm(&data, submitted)
			data.Error = validationMessage(err)
			h.renderAccountForm(w, r, http.StatusUnprocessableEntity, data, true)
			return
		}
		h.writeError(w, r, err)
		return
	}
	h.renderUpdateSuccess(w, r, userID, id, origin)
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
	change func(context.Context, uuid.UUID, uuid.UUID) error,
) {
	userID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	if err := change(r.Context(), userID, id); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.renderMutation(w, r, userID, id)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	if err := h.commands.Delete(r.Context(), userID, id); err != nil {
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

func (h *Handler) renderMutation(w http.ResponseWriter, r *http.Request, userID, id uuid.UUID) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/accounts/"+id.String(), http.StatusSeeOther)
		return
	}
	data, err := h.detailData(r.Context(), userID, id, url.Values{})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, accountContent(data))
}

func (h *Handler) renderUpdateSuccess(
	w http.ResponseWriter,
	r *http.Request,
	userID, id uuid.UUID,
	origin string,
) {
	if !isHTMX(r) {
		if origin == "detail" {
			http.Redirect(w, r, "/accounts/"+id.String(), http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/accounts", http.StatusSeeOther)
		}
		return
	}
	if origin == "detail" {
		data, err := h.detailData(r.Context(), userID, id, url.Values{})
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		render(w, r, http.StatusOK, accountContent(data))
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
	list, err := h.currencyQueries.List(ctx, pagination.New(1, pagination.MaxPageSize))
	if err != nil {
		return accountFormData{}, err
	}
	data := accountFormData{
		Title: "New account",
		Intro: "Set the ledger baseline. " +
			"You can add transactions immediately after this date.",
		Action:            "/accounts",
		SubmitLabel:       "Create account",
		Origin:            "list",
		Target:            "#accounts-content",
		Currencies:        list.Items,
		Type:              string(accounts.Checking),
		OpeningBalance:    "0.00",
		OpeningDate:       time.Now().UTC().Format("2006-01-02"),
		IncludeInPosition: true,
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
		Title:          "Edit account",
		Intro:          "Correct the account details without changing its currency or ledger start date.",
		Action:         "/accounts/" + account.UUID.String() + "/rename",
		SubmitLabel:    "Save account",
		AccountID:      account.UUID.String(),
		Name:           account.Name,
		CurrencyCode:   account.Currency.Code,
		Type:           string(account.Type),
		OpeningBalance: amountInput(account.OpeningBalanceCents),
		OpeningDate: account.OpeningBalanceAt.Format(
			"02 Jan 2006",
		),
		OpeningAt:         account.OpeningBalanceAt.Format(time.RFC3339),
		IncludeInPosition: account.IncludeInPosition,
		Origin:            origin,
		Target:            target,
		Edit:              true,
	}
}

func (h *Handler) renderAccountForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	data accountFormData,
	retarget bool,
) {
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

func (h *Handler) listData(r *http.Request) (accountsPageData, error) {
	userID, ok := principal(r)
	if !ok {
		return accountsPageData{}, errors.New("authentication required")
	}
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(number, pageSize)
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	listResult := make(chan queryResult[pagination.Result[accounts.AccountView]], 1)
	positionResult := make(chan queryResult[[]accounts.CurrencyPosition], 1)
	go func() {
		value, err := h.queries.List(r.Context(), userID, accounts.Filter{Search: search}, page)
		listResult <- queryResult[pagination.Result[accounts.AccountView]]{value, err}
	}()
	go func() {
		value, err := h.queries.Position(r.Context(), userID)
		positionResult <- queryResult[[]accounts.CurrencyPosition]{value, err}
	}()
	list, position := <-listResult, <-positionResult
	if list.err != nil {
		return accountsPageData{}, list.err
	}
	if position.err != nil {
		return accountsPageData{}, position.err
	}
	data := accountsPageData{
		Accounts: list.value.Items,
		Position: position.value,
		Search:   search,
		Page:     page.Number,
		Total:    list.value.Total,
	}
	for _, account := range data.Accounts {
		if len(data.Groups) == 0 ||
			data.Groups[len(data.Groups)-1].Currency.Code != account.Currency.Code {
			data.Groups = append(data.Groups, accountGroup{Currency: account.Currency})
		}
		last := len(data.Groups) - 1
		data.Groups[last].Accounts = append(data.Groups[last].Accounts, account)
	}
	if len(data.Accounts) > 0 {
		data.From = page.Offset() + 1
		data.To = page.Offset() + len(data.Accounts)
	}
	if page.Number > 1 {
		data.PreviousURL = accountPageURL(search, page.Number-1)
	}
	if page.Offset()+len(data.Accounts) < data.Total {
		data.NextURL = accountPageURL(search, page.Number+1)
	}
	return data, nil
}

func (h *Handler) detailData(
	ctx context.Context,
	userID, id uuid.UUID,
	values url.Values,
) (accountPageData, error) {
	number, _ := strconv.Atoi(values.Get("activity_page"))
	page := pagination.New(number, activityPageSize)
	accountResult := make(chan queryResult[accounts.AccountView], 1)
	activityResult := make(chan queryResult[pagination.Result[transactions.View]], 1)
	go func() {
		value, err := h.queries.Get(ctx, userID, id)
		accountResult <- queryResult[accounts.AccountView]{value, err}
	}()
	go func() {
		value, err := h.transactionQueries.ListAccountActivity(ctx, userID, id, page)
		activityResult <- queryResult[pagination.Result[transactions.View]]{value, err}
	}()
	account, activity := <-accountResult, <-activityResult
	if account.err != nil {
		return accountPageData{}, account.err
	}
	if activity.err != nil {
		return accountPageData{}, activity.err
	}
	data := accountPageData{
		Account:       account.value,
		Activity:      activity.value.Items,
		ActivityPage:  page.Number,
		ActivityTotal: activity.value.Total,
	}
	if len(data.Activity) > 0 {
		data.ActivityFrom = page.Offset() + 1
		data.ActivityTo = page.Offset() + len(data.Activity)
	}
	if page.Number > 1 {
		data.PreviousURL = fmt.Sprintf("/accounts/%s?activity_page=%d", id, page.Number-1)
	}
	if page.Offset()+len(data.Activity) < data.ActivityTotal {
		data.NextURL = fmt.Sprintf("/accounts/%s?activity_page=%d", id, page.Number+1)
	}
	return data, nil
}

func accountFormFromRequest(r *http.Request) accountFormData {
	return accountFormData{
		Name: r.FormValue(
			"name",
		),
		CurrencyCode:   r.FormValue("currency_code"),
		Type:           r.FormValue("type"),
		OpeningBalance: r.FormValue("opening_balance"),
		OpeningDate:    r.FormValue("opening_date"),
		OpeningAt: r.FormValue(
			"opening_at",
		),
		IncludeInPosition: r.FormValue("include_in_position") == "on",
	}
}

func accountCreateInputFromRequest(r *http.Request) (accounts.CreateInput, accountFormData, error) {
	form := accountFormFromRequest(r)
	cents, err := money.ParseSignedCents(form.OpeningBalance)
	if err != nil {
		return accounts.CreateInput{}, form, err
	}
	openingAt, err := time.Parse("2006-01-02", form.OpeningDate)
	if err != nil {
		return accounts.CreateInput{}, form, accounts.ErrInvalidOpening
	}
	return accounts.CreateInput{
		Name:                form.Name,
		CurrencyCode:        form.CurrencyCode,
		Type:                form.Type,
		OpeningBalanceCents: cents,
		OpeningBalanceAt:    openingAt,
		IncludeInPosition:   form.IncludeInPosition,
	}, form, nil
}

func accountUpdateInputFromRequest(r *http.Request) (accounts.UpdateInput, accountFormData, error) {
	form := accountFormData{
		Name: r.FormValue(
			"name",
		),
		CurrencyCode:   r.FormValue("currency_code"),
		Type:           r.FormValue("type"),
		OpeningBalance: r.FormValue("opening_balance"),
		OpeningDate:    r.FormValue("opening_date"),
		OpeningAt: r.FormValue(
			"opening_at",
		),
		IncludeInPosition: r.FormValue("include_in_position") == "on",
	}
	cents, err := money.ParseSignedCents(form.OpeningBalance)
	if err != nil {
		return accounts.UpdateInput{}, form, err
	}
	return accounts.UpdateInput{
		Name:                form.Name,
		Type:                form.Type,
		OpeningBalanceCents: cents,
		IncludeInPosition:   form.IncludeInPosition,
	}, form, nil
}

func applySubmittedForm(data *accountFormData, submitted accountFormData) {
	data.Name, data.CurrencyCode, data.Type = submitted.Name, submitted.CurrencyCode, submitted.Type
	data.OpeningBalance, data.IncludeInPosition = submitted.OpeningBalance, submitted.IncludeInPosition
	if submitted.OpeningDate != "" {
		data.OpeningDate = submitted.OpeningDate
	}
	if submitted.OpeningAt != "" {
		data.OpeningAt = submitted.OpeningAt
	}
}

func normalizedOrigin(value string) string {
	if value == "detail" {
		return "detail"
	}
	return "list"
}

func principal(r *http.Request) (uuid.UUID, bool) {
	p, ok := identity.PrincipalFromContext(r.Context())
	return p.UserID, ok
}

func (h *Handler) ids(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := principal(r)
	if !ok {
		h.writeStatus(w, r, http.StatusUnauthorized, "Authentication required.")
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("uuid"))
	if err != nil {
		h.writeStatus(w, r, http.StatusNotFound, "Account not found.")
		return uuid.Nil, uuid.Nil, false
	}
	return userID, id, true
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
		errors.Is(err, accounts.ErrInvalidType) || errors.Is(err, accounts.ErrInvalidOpening) ||
		errors.Is(err, accounts.ErrCurrencyNotFound) || errors.Is(err, money.ErrInvalidSignedAmount)
}

func validationMessage(err error) string {
	switch {
	case errors.Is(err, accounts.ErrInvalidName):
		return "Enter an account name."
	case errors.Is(err, accounts.ErrInvalidCurrency), errors.Is(err, accounts.ErrCurrencyNotFound):
		return "Select a valid currency."
	case errors.Is(err, accounts.ErrInvalidType):
		return "Select a valid account type."
	case errors.Is(err, accounts.ErrInvalidOpening), errors.Is(err, money.ErrInvalidSignedAmount):
		return "Enter a valid opening balance and as-of date."
	default:
		return "Check the account details."
	}
}

func accountPageURL(search string, page int) string {
	values := url.Values{"page": {strconv.Itoa(page)}}
	if search != "" {
		values.Set("q", search)
	}
	return "/accounts?" + values.Encode()
}

func amountInput(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

func moneyDisplay(symbol, code string, cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "−", -cents
	}
	return fmt.Sprintf("%s%s%d.%02d %s", sign, symbol, cents/100, cents%100, code)
}

func moneyTone(cents int64) string {
	if cents < 0 {
		return "text-negative"
	}
	if cents > 0 {
		return "text-positive"
	}
	return ""
}

func optionalDate(value *time.Time) string {
	if value == nil {
		return "No activity"
	}
	return value.UTC().Format("02 Jan 2006")
}

func transactionTone(value transactions.Type) string {
	if value == transactions.Income {
		return "text-positive"
	}
	return "text-negative"
}

func signedAmount(item transactions.View) string {
	sign := "−"
	if item.Type == transactions.Income {
		sign = "+"
	}
	return sign + moneyDisplay(item.CurrencySymbol, item.CurrencyCode, item.AmountCents)
}
