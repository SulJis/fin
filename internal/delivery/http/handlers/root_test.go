package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/suljis/fin/internal/delivery/http/handlers"
)

func TestRootRendersNavigationIndex(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handlers.RootHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
		!strings.Contains(response.Body.String(), `aria-label="Fin areas"`) ||
		!strings.Contains(response.Body.String(), `href="/assets/app.css"`) ||
		!strings.Contains(response.Body.String(), `href="/transactions"`) {
		t.Fatalf("unexpected root response: %d %s", response.Code, response.Body.String())
	}
}
