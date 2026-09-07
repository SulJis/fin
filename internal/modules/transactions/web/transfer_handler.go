package web

import (
	"errors"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	accounts "github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/transactions"
)

type transferFormData struct {
	Title, Intro, Action, DeleteAction, SubmitLabel             string
	SourceAccountID, DestinationAccountID                       string
	SourceAmount, DestinationAmount, ExchangeRate               string
	CommissionSide, CommissionAmount, CommissionCategoryID      string
	OccurredAt, OccurredUTC, TimezoneOffset, Description, Error string
	Accounts                                                    []accounts.AccountView
	ExpenseCategories                                           []categoryOption
	Edit, PreserveLocal                                         bool
}

type categoryOption struct{ ID, Name string }

func (h *Handler) newTransferForm(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	refs, err := h.references(r.Context(), userID)
	if err != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	form := newTransferFormData(refs, clock.Now().UTC())
	if requested := r.URL.Query().Get("account_id"); requested != "" {
		for _, account := range refs.ActiveAccounts {
			if account.UUID.String() == requested {
				form.SourceAccountID = requested
				break
			}
		}
	}
	h.renderTransferForm(w, r, http.StatusOK, form, false)
}

func (h *Handler) createTransfer(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	form := readTransferForm(r, false)
	input, err := parseTransferInput(form)
	if err == nil {
		_, err = h.transferCommands.CreateTransfer(r.Context(), userID, input)
	}
	if err != nil {
		h.transferFormFailure(w, r, userID, form, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) editTransferForm(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Transfer not found.")
		return
	}
	item, err := h.transferQueries.GetTransfer(r.Context(), userID, id)
	if errors.Is(err, transactions.ErrTransferNotFound) {
		h.status(w, r, 404, "Transfer not found.")
		return
	}
	refs, refsErr := h.references(r.Context(), userID)
	if err != nil || refsErr != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	h.renderTransferForm(w, r, http.StatusOK, editTransferFormData(item, refs), false)
}

func (h *Handler) updateTransfer(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Transfer not found.")
		return
	}
	form := readTransferForm(r, true)
	form.Action = "/transfers/" + id.String() + "/update"
	form.DeleteAction = "/transfers/" + id.String() + "/delete"
	input, err := parseTransferInput(form)
	if err == nil {
		err = h.transferCommands.UpdateTransfer(r.Context(), userID, id, input)
	}
	if err != nil {
		h.transferFormFailure(w, r, userID, form, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) deleteTransfer(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Transfer not found.")
		return
	}
	if err := h.transferCommands.DeleteTransfer(r.Context(), userID, id); err != nil {
		if errors.Is(err, transactions.ErrTransferNotFound) {
			h.status(w, r, 404, "Transfer not found.")
			return
		}
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	h.success(w, r)
}

func (h *Handler) rateSuggestion(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	sourceID, sourceErr := uuid.Parse(r.URL.Query().Get("source_account_id"))
	destinationID, destinationErr := uuid.Parse(r.URL.Query().Get("destination_account_id"))
	if sourceErr != nil || destinationErr != nil || sourceID == destinationID {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	asOf := clock.Now().UTC()
	if value := r.URL.Query().Get("occurred_at"); value != "" {
		if parsed, err := parseOccurred(value, r.URL.Query().Get("timezone_offset_minutes")); err == nil {
			asOf = parsed
		}
	}
	suggestion, err := h.transferQueries.LatestRate(
		r.Context(), userID, sourceID, destinationID, asOf,
	)
	if errors.Is(err, transactions.ErrTransferNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	render(w, r, http.StatusOK, rateSuggestionFragment(suggestion))
}

func (h *Handler) transferFormFailure(
	w http.ResponseWriter,
	r *http.Request,
	userID uuid.UUID,
	form transferFormData,
	err error,
) {
	if errors.Is(err, transactions.ErrTransferNotFound) {
		h.status(w, r, 404, "Transfer not found.")
		return
	}
	if !isTransferValidationError(err) {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	refs, refsErr := h.references(r.Context(), userID)
	if refsErr != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	form.Accounts = transferEntryAccounts(refs, form.SourceAccountID, form.DestinationAccountID)
	form.ExpenseCategories = expenseCategoryOptions(refs)
	form.Error, form.PreserveLocal = transferValidationMessage(err), true
	h.renderTransferForm(w, r, http.StatusUnprocessableEntity, form, true)
}

func (h *Handler) renderTransferForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form transferFormData,
	retarget bool,
) {
	component := templ.Component(transferFormPage(form))
	if isHTMX(r) {
		component = transferForm(form)
		if retarget {
			w.Header().Set("HX-Retarget", "#form-drawer-content")
			w.Header().Set("HX-Reswap", "innerHTML")
		}
	}
	render(w, r, status, component)
}

func newTransferFormData(refs referenceData, now time.Time) transferFormData {
	data := transferFormData{
		Title: "Add transfer", Intro: "Move money between two accounts as one reconciled event.",
		Action: "/transfers", SubmitLabel: "Add transfer",
		OccurredAt: now.Format("2006-01-02T15:04"), OccurredUTC: now.Format(time.RFC3339),
		Accounts: refs.ActiveAccounts, ExpenseCategories: expenseCategoryOptions(refs),
	}
	if len(data.Accounts) > 0 {
		data.SourceAccountID = data.Accounts[0].UUID.String()
	}
	if len(data.Accounts) > 1 {
		data.DestinationAccountID = data.Accounts[1].UUID.String()
	}
	return data
}

func editTransferFormData(item transactions.TransferView, refs referenceData) transferFormData {
	data := transferFormData{
		Title: "Edit transfer", Intro: "Correct both account movements and any commission together.",
		Action:       "/transfers/" + item.ID.String() + "/update",
		DeleteAction: "/transfers/" + item.ID.String() + "/delete", SubmitLabel: "Save transfer",
		SourceAccountID: item.Source.AccountID.String(), DestinationAccountID: item.Destination.AccountID.String(),
		SourceAmount: amount(item.Source.AmountCents), DestinationAmount: amount(item.Destination.AmountCents),
		ExchangeRate: item.ExchangeRate, OccurredAt: item.OccurredAt.UTC().Format("2006-01-02T15:04"),
		OccurredUTC: item.OccurredAt.UTC().Format(time.RFC3339), Description: item.Description,
		Accounts:          transferEntryAccounts(refs, item.Source.AccountID.String(), item.Destination.AccountID.String()),
		ExpenseCategories: expenseCategoryOptions(refs), Edit: true,
	}
	if item.Commission != nil {
		data.CommissionSide = string(item.CommissionSide)
		data.CommissionAmount = amount(item.Commission.AmountCents)
		data.CommissionCategoryID = item.Commission.CategoryID.String()
	}
	return data
}

func readTransferForm(r *http.Request, edit bool) transferFormData {
	title, intro, action, submit := "Add transfer", "Move money between two accounts as one reconciled event.", "/transfers", "Add transfer"
	if edit {
		title, intro, submit = "Edit transfer", "Correct both account movements and any commission together.", "Save transfer"
	}
	return transferFormData{
		Title: title, Intro: intro, Action: action, SubmitLabel: submit,
		SourceAccountID:      r.FormValue("source_account_id"),
		DestinationAccountID: r.FormValue("destination_account_id"),
		SourceAmount:         r.FormValue("source_amount"), DestinationAmount: r.FormValue("destination_amount"),
		ExchangeRate: r.FormValue("exchange_rate"), CommissionSide: r.FormValue("commission_side"),
		CommissionAmount:     r.FormValue("commission_amount"),
		CommissionCategoryID: r.FormValue("commission_category_id"),
		OccurredAt:           r.FormValue("occurred_at"), Description: r.FormValue("description"),
		TimezoneOffset: r.FormValue("timezone_offset_minutes"), Edit: edit, PreserveLocal: true,
	}
}

func parseTransferInput(form transferFormData) (transactions.TransferInput, error) {
	sourceID, err := uuid.Parse(form.SourceAccountID)
	if err != nil {
		return transactions.TransferInput{}, transactions.ErrInvalidInput
	}
	destinationID, err := uuid.Parse(form.DestinationAccountID)
	if err != nil {
		return transactions.TransferInput{}, transactions.ErrInvalidInput
	}
	commissionCategoryID := uuid.Nil
	if form.CommissionCategoryID != "" {
		commissionCategoryID, err = uuid.Parse(form.CommissionCategoryID)
		if err != nil {
			return transactions.TransferInput{}, transactions.ErrInvalidCommission
		}
	}
	occurredAt, err := parseOccurred(form.OccurredAt, form.TimezoneOffset)
	if err != nil {
		return transactions.TransferInput{}, err
	}
	return transactions.TransferInput{
		SourceAccountID: sourceID, DestinationAccountID: destinationID,
		SourceAmount: form.SourceAmount, DestinationAmount: form.DestinationAmount,
		ExchangeRate: form.ExchangeRate, CommissionSide: form.CommissionSide,
		CommissionAmount: form.CommissionAmount, CommissionCategoryID: commissionCategoryID,
		OccurredAt: occurredAt, Description: form.Description,
	}, nil
}

func expenseCategoryOptions(refs referenceData) []categoryOption {
	options := []categoryOption{}
	for _, category := range refs.Categories {
		if string(category.Type) == "expense" {
			options = append(options, categoryOption{ID: category.ID.String(), Name: category.Name})
		}
	}
	return options
}

func transferEntryAccounts(refs referenceData, selected ...string) []accounts.AccountView {
	result := append([]accounts.AccountView(nil), refs.ActiveAccounts...)
	for _, account := range refs.Accounts {
		if !account.Archived {
			continue
		}
		for _, id := range selected {
			if account.UUID.String() == id {
				result = append(result, account)
				break
			}
		}
	}
	return result
}

func isTransferValidationError(err error) bool {
	return isTransactionValidationError(err) || errors.Is(err, transactions.ErrSameAccount) ||
		errors.Is(err, transactions.ErrTransferValues) ||
		errors.Is(err, transactions.ErrExchangeRateRequired) ||
		errors.Is(err, transactions.ErrUnexpectedRate) ||
		errors.Is(err, transactions.ErrDestinationAmount) ||
		errors.Is(err, transactions.ErrInvalidCommission)
}

func transferValidationMessage(err error) string {
	switch {
	case errors.Is(err, transactions.ErrSameAccount):
		return "Choose two different accounts."
	case errors.Is(err, transactions.ErrTransferValues):
		return "Enter any two of amount sent, amount received, and exchange rate."
	case errors.Is(err, transactions.ErrExchangeRateRequired):
		return "Enter a positive exchange rate with up to 12 decimal places."
	case errors.Is(err, transactions.ErrUnexpectedRate):
		return "Remove the exchange rate when both accounts use the same currency."
	case errors.Is(err, transactions.ErrDestinationAmount):
		return "Check that the destination amount matches the exchange rate after cent rounding."
	case errors.Is(err, transactions.ErrInvalidCommission):
		return "Complete the commission side, amount, and expense category, or leave all three blank."
	default:
		return transactionValidationMessage(err)
	}
}

func rateDate(value time.Time) string { return value.UTC().Format("02 Jan 2006") }
