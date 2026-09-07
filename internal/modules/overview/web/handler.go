package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/overview"
)

type Queries interface {
	Get(context.Context, uuid.UUID, string) (overview.Projection, error)
}

type Handler struct{ queries Queries }

type pageData struct {
	overview.Projection
	ChartData      json.RawMessage
	InitialPeriod  periodView
	TransactionDay []transactionDayGroup
}

type periodView struct {
	Key, Label, Change, Conclusion, Tone string
}

type chartPayload struct {
	Currency string                 `json:"currency"`
	Periods  map[string]chartPeriod `json:"periods"`
}

type chartPeriod struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Change      string       `json:"changeLabel"`
	Conclusion  string       `json:"conclusion"`
	Tone        string       `json:"tone"`
	Points      []chartPoint `json:"points"`
}

type chartPoint struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
}

type transactionDayGroup struct {
	Day   time.Time
	Items []overview.Transaction
}

func NewHandler(queries Queries) *Handler { return &Handler{queries: queries} }

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.show)
}

func (h *Handler) show(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		h.renderStatus(w, r, http.StatusUnauthorized, "Authentication required.")
		return
	}
	projection, err := h.queries.Get(r.Context(), principal.UserID, r.URL.Query().Get("currency"))
	if err != nil {
		h.renderStatus(
			w,
			r,
			http.StatusInternalServerError,
			"The overview could not be loaded. Try again.",
		)
		return
	}
	data := newPageData(projection)
	component := templ.Component(overviewPage(data))
	if isHTMX(r) {
		component = overviewContent(data)
	}
	render(w, r, http.StatusOK, component)
}

func (h *Handler) renderStatus(w http.ResponseWriter, r *http.Request, status int, message string) {
	component := templ.Component(statusPage(status, message))
	if isHTMX(r) {
		component = statusContent(status, message)
	}
	render(w, r, status, component)
}

func newPageData(projection overview.Projection) pageData {
	data := pageData{
		Projection:     projection,
		TransactionDay: transactionDayGroups(projection.RecentTransactions),
	}
	if len(projection.Periods) == 0 {
		data.ChartData = json.RawMessage(`{"currency":"","periods":{}}`)
		return data
	}
	periods := make(map[string]chartPeriod, len(projection.Periods))
	for _, period := range projection.Periods {
		view := periodSummary(projection.Currency, period)
		points := make([]chartPoint, len(period.Points))
		for i, point := range period.Points {
			points[i] = chartPoint{
				Date:  point.At.UTC().Format(time.RFC3339),
				Value: point.BalanceCents,
			}
		}
		periods[period.Key] = chartPeriod{
			Title: chartTitle(period), Description: chartDescription(projection.Currency, period),
			Change: view.Change, Conclusion: view.Conclusion, Tone: view.Tone, Points: points,
		}
		if period.Key == "1m" {
			data.InitialPeriod = view
		}
	}
	payload, err := json.Marshal(chartPayload{Currency: projection.Currency.Code, Periods: periods})
	if err != nil {
		payload = []byte(`{"currency":"","periods":{}}`)
	}
	data.ChartData = payload
	return data
}

func (data pageData) InitialPeriodLabel() string {
	if len(data.Periods) == 0 {
		return "now"
	}
	return data.Periods[0].To.UTC().Format("2 Jan 2006, 15:04 UTC")
}

func overviewGridClass(data pageData) string {
	if data.Currency.Code == "" {
		return "overview-grid--empty"
	}
	return ""
}

func periodSummary(currency overview.Currency, period overview.Period) periodView {
	change := "Cash " + signedMoney(currency.Symbol, period.ChangeCents) + " over " + periodName(period.Key)
	conclusion, tone := "Your cash-account position held steady during this period.", ""
	if period.ChangeCents > 0 {
		conclusion, tone = "Your cash-account position increased during this period.", "text-positive"
	} else if period.ChangeCents < 0 {
		conclusion, tone = "Your cash-account position decreased during this period.", "text-negative"
	}
	return periodView{
		Key:        period.Key,
		Label:      period.Label,
		Change:     change,
		Conclusion: conclusion,
		Tone:       tone,
	}
}

func periodName(key string) string {
	switch key {
	case "1m":
		return "one month"
	case "3m":
		return "three months"
	case "6m":
		return "six months"
	case "ytd":
		return "the year to date"
	default:
		return "one year"
	}
}

func chartTitle(period overview.Period) string {
	return fmt.Sprintf(
		"Cash position from %s to %s",
		period.From.Format("2 Jan 2006"),
		period.To.Format("2 Jan 2006"),
	)
}

func chartDescription(currency overview.Currency, period overview.Period) string {
	if len(period.Points) == 0 {
		return "No position history is available for this period."
	}
	ending := period.Points[len(period.Points)-1].BalanceCents
	return fmt.Sprintf("%s cash-account position ending at %s.", currency.Code, money(currency.Symbol, ending))
}

func transactionDayGroups(items []overview.Transaction) []transactionDayGroup {
	groups := make([]transactionDayGroup, 0, len(items))
	for _, item := range items {
		day := time.Date(
			item.OccurredAt.UTC().Year(),
			item.OccurredAt.UTC().Month(),
			item.OccurredAt.UTC().Day(),
			0,
			0,
			0,
			0,
			time.UTC,
		)
		if len(groups) == 0 || !groups[len(groups)-1].Day.Equal(day) {
			groups = append(groups, transactionDayGroup{Day: day})
		}
		groups[len(groups)-1].Items = append(groups[len(groups)-1].Items, item)
	}
	return groups
}

func money(symbol string, cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "−", -cents
	}
	return sign + symbol + grouped(cents/100) + fmt.Sprintf(".%02d", cents%100)
}

func signedMoney(symbol string, cents int64) string {
	if cents > 0 {
		return "+" + money(symbol, cents)
	}
	return money(symbol, cents)
}

func grouped(value int64) string {
	raw := fmt.Sprintf("%d", value)
	for i := len(raw) - 3; i > 0; i -= 3 {
		raw = raw[:i] + "," + raw[i:]
	}
	return raw
}

func transactionAmount(item overview.Transaction) string {
	cents := item.AmountCents
	if item.Type == "expense" {
		cents = -cents
	}
	return signedNumber(cents)
}

func transferSourceAmount(item overview.Transaction) string {
	return "−" + item.CurrencySymbol + strings.TrimPrefix(signedNumber(item.AmountCents), "+")
}

func transferDestinationAmount(item overview.Transaction) string {
	return "+" + item.DestinationCurrencySymbol +
		strings.TrimPrefix(signedNumber(item.DestinationAmountCents), "+")
}

func signedNumber(cents int64) string {
	sign := ""
	if cents > 0 {
		sign = "+"
	} else if cents < 0 {
		sign, cents = "−", -cents
	}
	return sign + grouped(cents/100) + fmt.Sprintf(".%02d", cents%100)
}

func transactionTone(item overview.Transaction) string {
	if item.Type == "income" {
		return "text-positive"
	}
	return "text-negative"
}

func transactionLabel(item overview.Transaction) string {
	if item.Kind == "transfer" {
		if item.Description != "" {
			return "Transfer — " + item.Description
		}
		return "Transfer"
	}
	if item.Description != "" {
		return item.CategoryName + " — " + item.Description
	}
	return item.CategoryName
}

func activityEditURL(item overview.Transaction) string {
	if item.InvestmentPositionID != uuid.Nil {
		return "/portfolio/" + item.InvestmentPositionID.String()
	}
	if item.Kind == "transfer" {
		return "/transfers/" + item.ID.String() + "/edit"
	}
	return "/transactions/" + item.ID.String() + "/edit"
}

func activityDrawerTitle(item overview.Transaction) string {
	if item.InvestmentPositionID != uuid.Nil {
		return "Investment position"
	}
	if item.Kind == "transfer" {
		return "Transfer"
	}
	return "Transaction"
}

func activityAccount(item overview.Transaction) string {
	if item.Kind == "transfer" {
		return item.AccountName + " → " + item.DestinationAccountName
	}
	return item.AccountName
}

func activityCurrency(item overview.Transaction) string {
	if item.Kind == "transfer" && item.CurrencyCode != item.DestinationCurrencyCode {
		return item.CurrencyCode + " → " + item.DestinationCurrencyCode
	}
	return item.CurrencyCode
}

func moneyTone(cents int64) string {
	if cents > 0 {
		return "text-positive"
	}
	if cents < 0 {
		return "text-negative"
	}
	return ""
}

func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}

func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }
