package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/suljis/fin/internal/delivery/http/handlers"
)

func TestRootRendersOverviewShell(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handlers.RootHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
		!strings.Contains(response.Body.String(), `href="/" aria-current="page"`) ||
		!strings.Contains(response.Body.String(), `href="/assets/app.css"`) ||
		!strings.Contains(response.Body.String(), `aria-label="Overview"`) {
		t.Fatalf("unexpected root response: %d %s", response.Code, response.Body.String())
	}
}
