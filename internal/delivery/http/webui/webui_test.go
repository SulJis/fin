package webui_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/suljis/fin/internal/delivery/http/webui"
)

func TestRegisterRoutesServesLocalUIAssets(t *testing.T) {
	mux := http.NewServeMux()
	webui.RegisterRoutes(mux)

	for _, test := range []struct {
		path, contentType, content string
	}{
		{path: "/assets/app.css", contentType: "text/css", content: "--color-bg"},
		{path: "/assets/app.js", contentType: "text/javascript", content: "shouldSwap"},
		{path: "/assets/charts.js", contentType: "text/javascript", content: "FinCharts"},
		{path: "/assets/d3.v7.9.0.min.js", contentType: "text/javascript", content: "d3js.org v7.9.0"},
		{path: "/assets/htmx.min.js", contentType: "text/javascript", content: "htmx"},
		{path: "/assets/fonts/IBMPlexSans-Regular.woff2", contentType: "font/woff2", content: "wOF2"},
		{path: "/assets/fonts/IBMPlexMono-Regular.woff2", contentType: "font/woff2", content: "wOF2"},
	} {
		request := httptest.NewRequest(http.MethodGet, test.path, nil)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusOK ||
			!strings.Contains(response.Header().Get("Content-Type"), test.contentType) ||
			!strings.Contains(response.Body.String(), test.content) {
			t.Fatalf("unexpected %s response: %d %v", test.path, response.Code, response.Header())
		}
	}
}
