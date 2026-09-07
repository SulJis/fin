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

	"github.com/suljis/fin/internal/clock"
	accounts "github.com/suljis/fin/internal/modules/accounts"
	categories "github.com/suljis/fin/internal/modules/categories"
	identity "github.com/suljis/fin/internal/modules/identity"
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
	Get(context.Context, uuid.UUID, uuid.UUID) (transactions.View, error)
	List(
		context.Context,
		uuid.UUID,
		transactions.Filter,
		pagination.Page,
	) (pagination.Result[transactions.View], error)
}
type TransferCommands interface {
	CreateTransfer(context.Context, uuid.UUID, transactions.TransferInput) (uuid.UUID, error)
	UpdateTransfer(context.Context, uuid.UUID, uuid.UUID, transactions.TransferInput) error
	DeleteTransfer(context.Context, uuid.UUID, uuid.UUID) error
}
type TransferQueries interface {
	GetTransfer(context.Context, uuid.UUID, uuid.UUID) (transactions.TransferView, error)
	LatestRate(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, time.Time) (transactions.RateSuggestion, error)
}
type LedgerQueries interface {
	ListLedger(context.Context, uuid.UUID, transactions.Filter, pagination.Page) (pagination.Result[transactions.LedgerEvent], error)
}
type AccountQueries interface {
	List(
		context.Context,
		uuid.UUID,
		accounts.Filter,
		pagination.Page,
	) (pagination.Result[accounts.AccountView], error)
}
type CategoryQueries interface {
	List(
		context.Context,
		uuid.UUID,
		pagination.Page,
	) (pagination.Result[categories.Category], error)
}

type Handler struct {
	commands         Commands
	queries          Queries
	accountQueries   AccountQueries
	categoryQueries  CategoryQueries
	transferCommands TransferCommands
	transferQueries  TransferQueries
	ledgerQueries    LedgerQueries
}

type pageData struct {
	Transactions                                                    []transactions.View
	Events                                                          []transactions.LedgerEvent
	Accounts                                                        []accounts.AccountView
	Categories                                                      []categories.Category
	FilterAccount, FilterCategory, FilterType, FilterFrom, FilterTo string
	Page                                                            int
	Total, From, To                                                 int
	PreviousURL, NextURL                                            string
}

type transactionDayGroup struct {
	Day   time.Time
	Items []transactions.LedgerEvent
}

func transactionFiltersActive(data pageData) bool {
	return data.FilterAccount != "" || data.FilterCategory != "" || data.FilterType != "" ||
		data.FilterFrom != "" || data.FilterTo != ""
}

type transactionFormData struct {
	Title, Intro, Action, DeleteAction, SubmitLabel                           string
	AccountID, CategoryID, Type, Amount, OccurredAt, OccurredUTC, Description string
	TimezoneOffset, Error                                                     string
	ActiveAccounts                                                            []accounts.AccountView
	Categories                                                                []categories.Category
	Edit, PreserveLocal                                                       bool
}

type referenceData struct {
	Accounts, ActiveAccounts []accounts.AccountView
	Categories               []categories.Category
}
type queryResult[T any] struct {
	value T
	err   error
}

func NewHandler(
	commands Commands,
	queries Queries,
	accountQueries AccountQueries,
	categoryQueries CategoryQueries,
) *Handler {
	transferCommands, _ := commands.(TransferCommands)
	transferQueries, _ := queries.(TransferQueries)
	ledgerQueries, _ := queries.(LedgerQueries)
	return &Handler{
		commands:         commands,
		queries:          queries,
		accountQueries:   accountQueries,
		categoryQueries:  categoryQueries,
		transferCommands: transferCommands,
		transferQueries:  transferQueries,
		ledgerQueries:    ledgerQueries,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /transactions", h.list)
	mux.HandleFunc("GET /transactions/new", h.newForm)
	mux.HandleFunc("POST /transactions", h.create)
	mux.HandleFunc("GET /transactions/{uuid}/edit", h.editForm)
	mux.HandleFunc("POST /transactions/{uuid}/update", h.update)
	mux.HandleFunc("POST /transactions/{uuid}/delete", h.delete)
	mux.HandleFunc("GET /transfers/new", h.newTransferForm)
	mux.HandleFunc("POST /transfers", h.createTransfer)
	mux.HandleFunc("GET /transfers/rate-suggestion", h.rateSuggestion)
	mux.HandleFunc("GET /transfers/{uuid}/edit", h.editTransferForm)
	mux.HandleFunc("POST /transfers/{uuid}/update", h.updateTransfer)
	mux.HandleFunc("POST /transfers/{uuid}/delete", h.deleteTransfer)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) { h.showList(w, r, http.StatusOK) }

func (h *Handler) newForm(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	references, err := h.references(r.Context(), userID)
	if err != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	form := newTransactionForm(references, clock.Now().UTC())
	if requested := r.URL.Query().Get("account_id"); requested != "" {
		for _, account := range references.ActiveAccounts {
			if account.UUID.String() == requested {
				form.AccountID = requested
				break
			}
		}
	}
	h.renderForm(w, r, http.StatusOK, form, false)
}

func (h *Handler) editForm(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Transaction not found.")
		return
	}
	itemResult := make(chan queryResult[transactions.View], 1)
	referenceResult := make(chan queryResult[referenceData], 1)
	go func() {
		value, err := h.queries.Get(r.Context(), userID, id)
		itemResult <- queryResult[transactions.View]{value, err}
	}()
	go func() {
		value, err := h.references(r.Context(), userID)
		referenceResult <- queryResult[referenceData]{value, err}
	}()
	item, refs := <-itemResult, <-referenceResult
	if errors.Is(item.err, transactions.ErrNotFound) {
		h.status(w, r, 404, "Transaction not found.")
		return
	}
	if item.err != nil || refs.err != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	h.renderForm(w, r, http.StatusOK, editTransactionForm(item.value, refs.value), false)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, 401, "Authentication required.")
		return
	}
	form := readForm(r, false)
	input, err := parseInput(form)
	if err == nil {
		_, err = h.commands.Create(r.Context(), userID, input)
	}
	if err != nil {
		h.formFailure(w, r, userID, form, err)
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
	form := readForm(r, true)
	form.Action = "/transactions/" + id.String() + "/update"
	form.DeleteAction = "/transactions/" + id.String() + "/delete"
	input, err := parseInput(form)
	if err == nil {
		err = h.commands.Update(r.Context(), userID, id, input)
	}
	if err != nil {
		h.formFailure(w, r, userID, form, err)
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
		if errors.Is(err, transactions.ErrNotFound) {
			h.status(w, r, 404, "Transaction not found.")
			return
		}
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	h.success(w, r)
}

func (h *Handler) showList(w http.ResponseWriter, r *http.Request, status int) {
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
	transactionsResult := make(chan queryResult[pagination.Result[transactions.LedgerEvent]], 1)
	referenceResult := make(chan queryResult[referenceData], 1)
	go func() {
		if h.ledgerQueries != nil {
			value, queryErr := h.ledgerQueries.ListLedger(r.Context(), userID, filter, page)
			transactionsResult <- queryResult[pagination.Result[transactions.LedgerEvent]]{value, queryErr}
			return
		}
		value, queryErr := h.queries.List(r.Context(), userID, filter, page)
		events := make([]transactions.LedgerEvent, len(value.Items))
		for i := range value.Items {
			item := value.Items[i]
			events[i] = transactions.LedgerEvent{
				Kind: transactions.ActivityTransaction, OccurredAt: item.OccurredAt, Transaction: &item,
			}
		}
		transactionsResult <- queryResult[pagination.Result[transactions.LedgerEvent]]{
			value: pagination.Result[transactions.LedgerEvent]{Items: events, Total: value.Total, Page: value.Page},
			err:   queryErr,
		}
	}()
	go func() {
		value, queryErr := h.references(r.Context(), userID)
		referenceResult <- queryResult[referenceData]{value, queryErr}
	}()
	transactionQuery, references := <-transactionsResult, <-referenceResult
	if transactionQuery.err != nil || references.err != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	list := transactionQuery.value
	data := pageData{
		Events:     list.Items,
		Accounts:   references.value.Accounts,
		Categories: references.value.Categories,
		FilterAccount: r.URL.Query().
			Get("account_id"),
		FilterCategory: r.URL.Query().Get("category_id"),
		FilterType:     r.URL.Query().Get("type"),
		FilterFrom:     r.URL.Query().Get("occurred_from"),
		FilterTo:       r.URL.Query().Get("occurred_to"),
		Page:           page.Number,
		Total:          list.Total,
	}
	if len(data.Events) > 0 {
		data.From, data.To = page.Offset()+1, page.Offset()+len(data.Events)
	}
	if page.Number > 1 {
		data.PreviousURL = pageURL(r.URL.Query(), page.Number-1)
	}
	if page.Offset()+len(list.Items) < list.Total {
		data.NextURL = pageURL(r.URL.Query(), page.Number+1)
	}
	component := templ.Component(transactionsPage(data))
	if isHTMX(r) {
		component = transactionsContent(data)
	}
	render(w, r, status, component)
}

func (h *Handler) references(ctx context.Context, userID uuid.UUID) (referenceData, error) {
	accountsResult := make(chan queryResult[pagination.Result[accounts.AccountView]], 1)
	categoriesResult := make(chan queryResult[pagination.Result[categories.Category]], 1)
	go func() {
		value, err := h.accountQueries.List(
			ctx,
			userID,
			accounts.Filter{},
			pagination.New(1, pagination.MaxPageSize),
		)
		accountsResult <- queryResult[pagination.Result[accounts.AccountView]]{value, err}
	}()
	go func() {
		value, err := h.categoryQueries.List(ctx, userID, pagination.New(1, pagination.MaxPageSize))
		categoriesResult <- queryResult[pagination.Result[categories.Category]]{value, err}
	}()
	accountList, categoryList := <-accountsResult, <-categoriesResult
	if accountList.err != nil {
		return referenceData{}, accountList.err
	}
	if categoryList.err != nil {
		return referenceData{}, categoryList.err
	}
	data := referenceData{Accounts: accountList.value.Items, Categories: categoryList.value.Items}
	for _, account := range data.Accounts {
		if !account.Archived {
			data.ActiveAccounts = append(data.ActiveAccounts, account)
		}
	}
	return data, nil
}

func (h *Handler) formFailure(
	w http.ResponseWriter,
	r *http.Request,
	userID uuid.UUID,
	form transactionFormData,
	err error,
) {
	if errors.Is(err, transactions.ErrNotFound) {
		h.status(w, r, 404, "Transaction not found.")
		return
	}
	if !isTransactionValidationError(err) {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	references, referenceErr := h.references(r.Context(), userID)
	if referenceErr != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	form.ActiveAccounts, form.Categories = entryAccounts(
		references,
		form.AccountID,
	), references.Categories
	form.Error, form.PreserveLocal = transactionValidationMessage(err), true
	h.renderForm(w, r, http.StatusUnprocessableEntity, form, true)
}

func (h *Handler) renderForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form transactionFormData,
	retarget bool,
) {
	component := templ.Component(transactionFormPage(form))
	if isHTMX(r) {
		component = transactionForm(form)
		if retarget {
			w.Header().Set("HX-Retarget", "#form-drawer-content")
			w.Header().Set("HX-Reswap", "innerHTML")
		}
	}
	render(w, r, status, component)
}

func (h *Handler) success(w http.ResponseWriter, r *http.Request) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/transactions", http.StatusSeeOther)
		return
	}
	w.Header().Set("HX-Trigger", "transactionChanged")
	w.WriteHeader(http.StatusNoContent)
}

func newTransactionForm(refs referenceData, now time.Time) transactionFormData {
	data := transactionFormData{
		Title:          "Add transaction",
		Intro:          "Record one movement with the minimum detail needed to recognize it later.",
		Action:         "/transactions",
		SubmitLabel:    "Add transaction",
		Type:           "expense",
		OccurredAt:     now.Format("2006-01-02T15:04"),
		OccurredUTC:    now.Format(time.RFC3339),
		ActiveAccounts: refs.ActiveAccounts,
		Categories:     refs.Categories,
	}
	if len(refs.ActiveAccounts) == 1 {
		data.AccountID = refs.ActiveAccounts[0].UUID.String()
	}
	return data
}

func editTransactionForm(item transactions.View, refs referenceData) transactionFormData {
	accountID := item.AccountID.String()
	return transactionFormData{
		Title:          "Edit transaction",
		Intro:          "Correct the recorded movement while keeping its account currency visible.",
		Action:         "/transactions/" + item.ID.String() + "/update",
		DeleteAction:   "/transactions/" + item.ID.String() + "/delete",
		SubmitLabel:    "Save transaction",
		AccountID:      accountID,
		CategoryID:     item.CategoryID.String(),
		Type:           string(item.Type),
		Amount:         amount(item.AmountCents),
		OccurredAt:     item.OccurredAt.UTC().Format("2006-01-02T15:04"),
		OccurredUTC:    item.OccurredAt.UTC().Format(time.RFC3339),
		Description:    item.Description,
		ActiveAccounts: entryAccounts(refs, accountID),
		Categories:     refs.Categories,
		Edit:           true,
	}
}

func entryAccounts(refs referenceData, selected string) []accounts.AccountView {
	result := append([]accounts.AccountView(nil), refs.ActiveAccounts...)
	for _, account := range result {
		if account.UUID.String() == selected {
			return result
		}
	}
	for _, account := range refs.Accounts {
		if account.UUID.String() == selected {
			return append(result, account)
		}
	}
	return result
}

func readForm(r *http.Request, edit bool) transactionFormData {
	title := "Add transaction"
	intro := "Record one movement with the minimum detail needed to recognize it later."
	action, submit := "/transactions", "Add transaction"
	if edit {
		title = "Edit transaction"
		intro = "Correct the recorded movement while keeping its account currency visible."
		submit = "Save transaction"
	}
	return transactionFormData{
		Title:          title,
		Intro:          intro,
		Action:         action,
		SubmitLabel:    submit,
		AccountID:      r.FormValue("account_id"),
		CategoryID:     r.FormValue("category_id"),
		Type:           r.FormValue("type"),
		Amount:         r.FormValue("amount"),
		OccurredAt:     r.FormValue("occurred_at"),
		Description:    r.FormValue("description"),
		TimezoneOffset: r.FormValue("timezone_offset_minutes"),
		Edit:           edit,
		PreserveLocal:  true,
	}
}

func parseInput(form transactionFormData) (transactions.Input, error) {
	accountID, err := uuid.Parse(form.AccountID)
	if err != nil {
		return transactions.Input{}, transactions.ErrInvalidInput
	}
	categoryID, err := uuid.Parse(form.CategoryID)
	if err != nil {
		return transactions.Input{}, transactions.ErrInvalidInput
	}
	occurredAt, err := parseOccurred(form.OccurredAt, form.TimezoneOffset)
	if err != nil {
		return transactions.Input{}, transactions.ErrInvalidInput
	}
	return transactions.Input{
		AccountID:   accountID,
		CategoryID:  categoryID,
		Type:        form.Type,
		Amount:      form.Amount,
		OccurredAt:  occurredAt,
		Description: form.Description,
	}, nil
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
		if value == "transfer" {
			filter.Kind = value
			return parseDateFilters(filter, values)
		}
		t, err := transactions.ParseType(value)
		if err != nil {
			return filter, err
		}
		filter.Type = t
	}
	return parseDateFilters(filter, values)
}

func parseDateFilters(filter transactions.Filter, values url.Values) (transactions.Filter, error) {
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

func isTransactionValidationError(err error) bool {
	return errors.Is(err, transactions.ErrInvalidInput) ||
		errors.Is(err, transactions.ErrInvalidType) ||
		errors.Is(err, transactions.ErrCategoryType) ||
		errors.Is(err, transactions.ErrAccountNotFound) ||
		errors.Is(err, transactions.ErrCategoryNotFound) ||
		errors.Is(err, transactions.ErrBeforeAccountOpening) ||
		errors.Is(err, transactions.ErrAccountArchived) ||
		errors.Is(err, money.ErrInvalidAmount)
}

func transactionValidationMessage(err error) string {
	switch {
	case errors.Is(err, transactions.ErrBeforeAccountOpening):
		return "Choose a date on or after the account opening balance date."
	case errors.Is(err, transactions.ErrAccountArchived):
		return "Unarchive the account before adding new activity."
	case errors.Is(err, transactions.ErrCategoryType):
		return "Choose a category that matches the transaction type."
	case errors.Is(err, transactions.ErrAccountNotFound):
		return "Choose an active account."
	case errors.Is(err, transactions.ErrCategoryNotFound):
		return "Choose an available category."
	case errors.Is(err, money.ErrInvalidAmount):
		return "Enter a positive amount with no more than two decimal places."
	case errors.Is(err, transactions.ErrInvalidType):
		return "Choose income or expense."
	default:
		return "Check the transaction details."
	}
}

func pageURL(values url.Values, page int) string {
	copyValues := url.Values{}
	for key, list := range values {
		copyValues[key] = append([]string(nil), list...)
	}
	copyValues.Set("page", strconv.Itoa(page))
	return "/transactions?" + copyValues.Encode()
}
func amount(cents int64) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }
func transactionDayGroups(items []transactions.LedgerEvent) []transactionDayGroup {
	groups := make([]transactionDayGroup, 0, len(items))
	for _, item := range items {
		day := item.OccurredAt.UTC().Truncate(24 * time.Hour)
		if len(groups) == 0 || !groups[len(groups)-1].Day.Equal(day) {
			groups = append(groups, transactionDayGroup{Day: day})
		}
		groups[len(groups)-1].Items = append(groups[len(groups)-1].Items, item)
	}
	return groups
}

func parseOccurred(value, timezoneOffset string) (time.Time, error) {
	location := time.UTC
	if timezoneOffset != "" {
		offset, err := strconv.Atoi(timezoneOffset)
		if err != nil || offset < -840 || offset > 840 {
			return time.Time{}, transactions.ErrInvalidInput
		}
		location = time.FixedZone("browser", -offset*60)
	}
	occurredAt, err := time.ParseInLocation("2006-01-02T15:04", value, location)
	if err != nil {
		return time.Time{}, transactions.ErrInvalidInput
	}
	return occurredAt.UTC(), nil
}

func transactionDayWeekday(value time.Time) string { return value.UTC().Format("Mon") }
func transactionDayPrimary(value time.Time) string { return value.UTC().Format("02 Jan") }
func transactionDayYear(value time.Time) string    { return value.UTC().Format("2006") }
func signedAmount(item transactions.View) string {
	sign := "−"
	if item.Type == transactions.Income {
		sign = "+"
	}
	return sign + item.CurrencySymbol + amount(item.AmountCents) + " " + item.CurrencyCode
}

func balanceDisplay(item transactions.View) string {
	cents, sign := item.BalanceAfterCents, ""
	if cents < 0 {
		sign, cents = "−", -cents
	}
	return fmt.Sprintf("%s%s%s %s", sign, item.CurrencySymbol, amount(cents), item.CurrencyCode)
}

func signedBalance(symbol string, cents int64, code string) string {
	sign := ""
	if cents < 0 {
		sign, cents = "−", -cents
	}
	return sign + symbol + amount(cents) + " " + code
}

func transactionTone(value transactions.Type) string {
	if value == transactions.Income {
		return "text-positive"
	}
	return "text-negative"
}

func balanceTone(cents int64) string {
	if cents < 0 {
		return "text-negative"
	}
	return "text-positive"
}

func transferSignedAmount(symbol string, cents int64, code, sign string) string {
	return sign + symbol + amount(cents) + " " + code
}

func transferCommissionLabel(item transactions.TransferView) string {
	if item.Commission == nil {
		return ""
	}
	currency, account := item.SourceCurrencyCode, item.SourceAccountName
	if item.CommissionSide == transactions.CommissionDestination {
		currency, account = item.DestinationCurrencyCode, item.DestinationAccountName
	}
	return "Fee " + amount(item.Commission.AmountCents) + " " + currency + " · " +
		item.CommissionCategoryName + " · charged to " + account
}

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
	component := templ.Component(statusPage(status, message))
	if isHTMX(r) {
		component = statusContent(status, message)
	}
	render(w, r, status, component)
}

func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}
func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }
