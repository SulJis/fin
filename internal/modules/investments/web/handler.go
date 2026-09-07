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

	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/investments"
	"github.com/suljis/fin/internal/pagination"
)

const pageSize = 50

type Commands interface {
	Create(context.Context, uuid.UUID, investments.PositionInput) (uuid.UUID, error)
	Update(context.Context, uuid.UUID, uuid.UUID, investments.PositionInput) error
	Archive(context.Context, uuid.UUID, uuid.UUID) error
	AddPayment(context.Context, uuid.UUID, uuid.UUID, investments.PaymentInput) error
	EditPayment(context.Context, uuid.UUID, uuid.UUID, investments.EditPaymentInput) error
	ReceivePayment(context.Context, uuid.UUID, uuid.UUID, investments.ReceivePaymentInput) error
	ReversePayment(context.Context, uuid.UUID, uuid.UUID) error
	RecordManualQuote(context.Context, uuid.UUID, uuid.UUID, investments.ManualQuoteInput) error
	RefreshQuote(context.Context, uuid.UUID, uuid.UUID) error
}

type Queries interface {
	List(context.Context, uuid.UUID, pagination.Page) (pagination.Result[investments.PositionView], error)
	Get(context.Context, uuid.UUID, uuid.UUID) (investments.PositionView, error)
	Upcoming(context.Context, uuid.UUID, int) ([]investments.PaymentView, error)
	Summary(context.Context, uuid.UUID) ([]investments.CurrencySummary, error)
}

type AccountQueries interface {
	List(context.Context, uuid.UUID, accounts.Filter, pagination.Page) (pagination.Result[accounts.AccountView], error)
}

type CurrencyQueries interface {
	List(context.Context, pagination.Page) (pagination.Result[currencies.CurrencyView], error)
}

type Handler struct {
	commands     Commands
	queries      Queries
	accounts     AccountQueries
	currencies   CurrencyQueries
	quoteEnabled bool
}

func NewHandler(commands Commands, queries Queries, accounts AccountQueries, currencies CurrencyQueries, quoteEnabled bool) *Handler {
	return &Handler{commands: commands, queries: queries, accounts: accounts, currencies: currencies, quoteEnabled: quoteEnabled}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /portfolio", h.list)
	mux.HandleFunc("GET /portfolio/new", h.newForm)
	mux.HandleFunc("POST /portfolio", h.create)
	mux.HandleFunc("GET /portfolio/{uuid}", h.detail)
	mux.HandleFunc("GET /portfolio/{uuid}/edit", h.editForm)
	mux.HandleFunc("POST /portfolio/{uuid}", h.update)
	mux.HandleFunc("POST /portfolio/{uuid}/archive", h.archive)
	mux.HandleFunc("POST /portfolio/{uuid}/payments", h.addPayment)
	mux.HandleFunc("POST /portfolio/payments/{uuid}/receive", h.receivePayment)
	mux.HandleFunc("POST /portfolio/payments/{uuid}/edit", h.editPayment)
	mux.HandleFunc("POST /portfolio/payments/{uuid}/reverse", h.reversePayment)
	mux.HandleFunc("POST /portfolio/{uuid}/quotes", h.manualQuote)
	mux.HandleFunc("POST /portfolio/{uuid}/refresh", h.refreshQuote)
	mux.HandleFunc("POST /portfolio/refresh", h.refreshAll)
}

type listData struct {
	Positions    []investments.PositionView
	Upcoming     []investments.PaymentView
	Summaries    []investments.CurrencySummary
	QuoteEnabled bool
	Message      string
}
type detailData struct {
	Position     investments.PositionView
	Accounts     []accounts.AccountView
	QuoteEnabled bool
	Error        string
}
type formData struct {
	Title, Action, Error string
	Edit                 bool
	PositionID           string
	Input                investments.PositionInput
	Currencies           []currencies.CurrencyView
	Accounts             []accounts.AccountView
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	data, err := h.listData(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	data.Message = r.URL.Query().Get("message")
	component := templ.Component(portfolioPage(data))
	if isHTMX(r) {
		component = portfolioContent(data)
	}
	render(w, r, http.StatusOK, component)
}

func (h *Handler) listData(ctx context.Context, userID uuid.UUID) (listData, error) {
	positions, err := h.queries.List(ctx, userID, pagination.New(1, pageSize))
	if err != nil {
		return listData{}, err
	}
	upcoming, err := h.queries.Upcoming(ctx, userID, 12)
	if err != nil {
		return listData{}, err
	}
	summaries, err := h.queries.Summary(ctx, userID)
	if err != nil {
		return listData{}, err
	}
	return listData{Positions: positions.Items, Upcoming: upcoming, Summaries: summaries, QuoteEnabled: h.quoteEnabled}, nil
}

func (h *Handler) newForm(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	data, err := h.baseForm(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	data.Title, data.Action = "New position", "/portfolio"
	data.Input.Type = string(investments.Deposit)
	data.Input.OpenedOn = time.Now().UTC().Format("2006-01-02")
	data.Input.PaymentFrequencyMonths = 12
	h.renderForm(w, r, http.StatusOK, data)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	input := parsePositionInput(r)
	id, err := h.commands.Create(r.Context(), userID, input)
	if err != nil {
		data, loadErr := h.baseForm(r.Context(), userID)
		if loadErr != nil {
			h.writeError(w, r, loadErr)
			return
		}
		data.Title, data.Action, data.Error, data.Input = "New position", "/portfolio", message(err), input
		h.renderForm(w, r, http.StatusUnprocessableEntity, data)
		return
	}
	h.redirect(w, r, "/portfolio/"+id.String())
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid position.")
		return
	}
	position, err := h.queries.Get(r.Context(), userID, id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	accountList, err := h.accounts.List(r.Context(), userID, accounts.Filter{}, pagination.New(1, pagination.MaxPageSize))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, positionPage(detailData{Position: position, Accounts: accountList.Items, QuoteEnabled: h.quoteEnabled}))
}

func (h *Handler) editForm(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid position.")
		return
	}
	position, err := h.queries.Get(r.Context(), userID, id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	data, err := h.baseForm(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	data.Title, data.Action, data.Edit, data.PositionID = "Edit position", "/portfolio/"+id.String(), true, id.String()
	data.Input = inputFromPosition(position.Position)
	h.renderForm(w, r, http.StatusOK, data)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid position.")
		return
	}
	input := parsePositionInput(r)
	if err := h.commands.Update(r.Context(), userID, id, input); err != nil {
		data, loadErr := h.baseForm(r.Context(), userID)
		if loadErr != nil {
			h.writeError(w, r, loadErr)
			return
		}
		data.Title, data.Action, data.Edit, data.PositionID, data.Error, data.Input = "Edit position", "/portfolio/"+id.String(), true, id.String(), message(err), input
		h.renderForm(w, r, http.StatusUnprocessableEntity, data)
		return
	}
	h.redirect(w, r, "/portfolio/"+id.String())
}

func (h *Handler) archive(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid position.")
		return
	}
	if err := h.commands.Archive(r.Context(), userID, id); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.redirect(w, r, "/portfolio")
}

func (h *Handler) addPayment(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid position.")
		return
	}
	if err := h.commands.AddPayment(r.Context(), userID, id, investments.PaymentInput{Kind: r.FormValue("kind"), DueOn: r.FormValue("due_on"), ExpectedAmount: r.FormValue("amount")}); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.redirect(w, r, "/portfolio/"+id.String())
}

func (h *Handler) editPayment(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid payment.")
		return
	}
	if err := h.commands.EditPayment(r.Context(), userID, id, investments.EditPaymentInput{Kind: r.FormValue("kind"), DueOn: r.FormValue("due_on"), ExpectedAmount: r.FormValue("amount")}); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.redirect(w, r, portfolioReturnPath(r))
}

func (h *Handler) receivePayment(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid payment.")
		return
	}
	receivedAt, _ := time.Parse("2006-01-02", r.FormValue("received_on"))
	accountID, _ := uuid.Parse(r.FormValue("account_id"))
	if err := h.commands.ReceivePayment(r.Context(), userID, id, investments.ReceivePaymentInput{ReceivedAt: receivedAt, Amount: r.FormValue("amount"), AccountID: accountID}); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.redirect(w, r, portfolioReturnPath(r))
}

func (h *Handler) reversePayment(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid payment.")
		return
	}
	if err := h.commands.ReversePayment(r.Context(), userID, id); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.redirect(w, r, portfolioReturnPath(r))
}

func (h *Handler) manualQuote(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid position.")
		return
	}
	if err := h.commands.RecordManualQuote(r.Context(), userID, id, investments.ManualQuoteInput{Price: r.FormValue("price"), ValuedOn: r.FormValue("valued_on")}); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.redirect(w, r, "/portfolio/"+id.String())
}

func (h *Handler) refreshQuote(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, http.StatusBadRequest, "Invalid position.")
		return
	}
	if err := h.commands.RefreshQuote(r.Context(), userID, id); err != nil {
		h.redirect(w, r, "/portfolio/"+id.String()+"?message=Quote+refresh+failed; enter+a+manual+price.")
		return
	}
	h.redirect(w, r, "/portfolio/"+id.String())
}

func (h *Handler) refreshAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	list, err := h.queries.List(r.Context(), userID, pagination.New(1, pagination.MaxPageSize))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	failures := 0
	for _, item := range list.Items {
		if item.Type == investments.ETF {
			if refreshErr := h.commands.RefreshQuote(r.Context(), userID, item.ID); refreshErr != nil {
				failures++
			}
		}
	}
	destination := "/portfolio?message=Quotes+refreshed."
	if failures > 0 {
		destination = "/portfolio?message=" + strconv.Itoa(failures) + "+quote+refreshes+failed;+last+values+were+kept."
	}
	h.redirect(w, r, destination)
}

func (h *Handler) baseForm(ctx context.Context, userID uuid.UUID) (formData, error) {
	currencyList, err := h.currencies.List(ctx, pagination.New(1, pagination.MaxPageSize))
	if err != nil {
		return formData{}, err
	}
	accountList, err := h.accounts.List(ctx, userID, accounts.Filter{}, pagination.New(1, pagination.MaxPageSize))
	if err != nil {
		return formData{}, err
	}
	return formData{Currencies: currencyList.Items, Accounts: accountList.Items}, nil
}

func parsePositionInput(r *http.Request) investments.PositionInput {
	typ := r.FormValue("type")
	prefix := typ + "_"
	frequency, _ := strconv.Atoi(r.FormValue(prefix + "payment_frequency_months"))
	funding, _ := uuid.Parse(r.FormValue("funding_account_id"))
	return investments.PositionInput{Type: typ, Name: r.FormValue("name"), CurrencyCode: r.FormValue("currency_code"), OpenedOn: r.FormValue("opened_on"), MaturityOn: r.FormValue(prefix + "maturity_on"), Principal: r.FormValue("deposit_principal"), FaceValue: r.FormValue("ovdp_face_value"), Quantity: r.FormValue(prefix + "quantity"), AnnualRate: r.FormValue(prefix + "annual_rate"), PaymentFrequencyMonths: frequency, CapitalizesInterest: r.FormValue("deposit_capitalizes_interest") == "on", Ticker: r.FormValue("etf_ticker"), MICCode: r.FormValue("etf_mic_code"), AcquisitionValue: r.FormValue("acquisition_value"), FundingAccountID: funding}
}

func inputFromPosition(p investments.Position) investments.PositionInput {
	result := investments.PositionInput{Type: string(p.Type), Name: p.Name, CurrencyCode: p.CurrencyCode, OpenedOn: p.OpenedOn.Format("2006-01-02"), Principal: amountInput(p.PrincipalCents), FaceValue: amountInput(p.FaceValueCents), Quantity: p.Quantity, AnnualRate: p.AnnualRate, PaymentFrequencyMonths: p.PaymentFrequencyMonths, CapitalizesInterest: p.CapitalizesInterest, Ticker: p.Ticker, MICCode: p.MICCode, AcquisitionValue: amountInput(p.AcquisitionValueCents), FundingAccountID: p.FundingAccountID}
	if p.MaturityOn != nil {
		result.MaturityOn = p.MaturityOn.Format("2006-01-02")
	}
	return result
}

func (h *Handler) renderForm(w http.ResponseWriter, r *http.Request, status int, data formData) {
	component := templ.Component(positionFormPage(data))
	if isHTMX(r) {
		component = positionForm(data)
	}
	render(w, r, status, component)
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request, destination string) {
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", destination)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	text := "The portfolio request could not be completed."
	if errors.Is(err, investments.ErrNotFound) || errors.Is(err, investments.ErrPaymentNotFound) {
		status, text = http.StatusNotFound, "The investment record was not found."
	}
	if errors.Is(err, investments.ErrInvalidInput) {
		status, text = http.StatusUnprocessableEntity, "Check the investment details and try again."
	}
	h.status(w, r, status, text)
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request, status int, text string) {
	render(w, r, status, portfolioStatusPage(status, text))
}

func principal(r *http.Request) (uuid.UUID, bool) {
	value, ok := identity.PrincipalFromContext(r.Context())
	return value.UserID, ok
}

func ids(r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := principal(r)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("uuid"))
	return userID, id, err == nil
}
func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }
func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}
func message(error) string { return "Check required values, dates, currency, and account links." }
func amountInput(cents int64) string {
	if cents == 0 {
		return ""
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func money(symbol string, cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "−", -cents
	}
	raw := fmt.Sprintf("%d", cents/100)
	for index := len(raw) - 3; index > 0; index -= 3 {
		raw = raw[:index] + "," + raw[index:]
	}
	return sign + symbol + raw + fmt.Sprintf(".%02d", cents%100)
}
func date(value time.Time) string { return value.Format("2 Jan 2006") }
func paymentKind(kind investments.PaymentKind) string {
	if kind == investments.Redemption {
		return "Maturity"
	}
	if kind == investments.Coupon {
		return "Coupon"
	}
	if kind == investments.Capitalization {
		return "Capitalized interest"
	}
	return "Interest"
}

func portfolioReturnPath(r *http.Request) string {
	ref, err := url.Parse(r.Referer())
	if err == nil && ref.Host == "" && strings.HasPrefix(ref.Path, "/portfolio") {
		if ref.RawQuery != "" {
			return ref.Path + "?" + ref.RawQuery
		}
		return ref.Path
	}
	return "/portfolio"
}
func stringsEqual(a, b string) bool { return strings.EqualFold(a, b) }
