package twelvedata

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/suljis/fin/internal/modules/investments"
)

type Provider struct {
	client          *http.Client
	baseURL, apiKey string
}

func New(client *http.Client, baseURL, apiKey string) *Provider {
	return &Provider{client: client, baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey}
}

func (p *Provider) Latest(ctx context.Context, request investments.QuoteRequest) (investments.MarketQuote, error) {
	endpoint, err := url.Parse(p.baseURL + "/eod")
	if err != nil {
		return investments.MarketQuote{}, investments.ErrQuoteUnavailable
	}
	query := endpoint.Query()
	query.Set("symbol", request.Ticker)
	query.Set("type", "ETF")
	query.Set("apikey", p.apiKey)
	if request.MICCode != "" {
		query.Set("mic_code", request.MICCode)
	}
	endpoint.RawQuery = query.Encode()
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return investments.MarketQuote{}, investments.ErrQuoteUnavailable
	}
	response, err := p.client.Do(httpRequest)
	if err != nil {
		return investments.MarketQuote{}, fmt.Errorf("twelve data request: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return investments.MarketQuote{}, investments.ErrQuoteUnavailable
	}
	var payload struct {
		Close, Currency, Datetime, Status, Message string
	}
	if err = json.NewDecoder(response.Body).Decode(&payload); err != nil || payload.Status == "error" || payload.Close == "" {
		return investments.MarketQuote{}, investments.ErrQuoteUnavailable
	}
	valuedOn, err := time.Parse("2006-01-02", payload.Datetime)
	if err != nil {
		return investments.MarketQuote{}, investments.ErrQuoteUnavailable
	}
	return investments.MarketQuote{Price: payload.Close, CurrencyCode: payload.Currency, ValuedOn: valuedOn.UTC(), Source: "Twelve Data EOD"}, nil
}
