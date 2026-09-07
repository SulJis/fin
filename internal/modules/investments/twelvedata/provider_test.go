package twelvedata_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/suljis/fin/internal/modules/investments"
	"github.com/suljis/fin/internal/modules/investments/twelvedata"
)

func TestProviderReadsDatedEODQuoteAndDisambiguatesWithMIC(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("symbol") != "VWCE" || r.URL.Query().Get("mic_code") != "XETR" || r.URL.Query().Get("apikey") != "secret" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"close":"137.42","currency":"EUR","datetime":"2026-08-11"}`))
	}))
	defer server.Close()
	quote, err := twelvedata.New(server.Client(), server.URL, "secret").Latest(context.Background(), investments.QuoteRequest{Ticker: "VWCE", MICCode: "XETR"})
	if err != nil {
		t.Fatal(err)
	}
	if quote.Price != "137.42" || quote.CurrencyCode != "EUR" || quote.ValuedOn.Format("2006-01-02") != "2026-08-11" {
		t.Fatalf("unexpected quote: %+v", quote)
	}
}
