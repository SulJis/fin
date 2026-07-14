package webui_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/suljis/fin/internal/delivery/http/webui"
)

func TestAppPageRendersSharedDocumentAndActiveNavigation(t *testing.T) {
	var body bytes.Buffer
	err := webui.AppPage(
		"Accounts — Fin",
		webui.NavigationAccounts,
		webui.EmptyState("No accounts yet."),
	).Render(context.Background(), &body)
	if err != nil {
		t.Fatalf("render app page: %v", err)
	}

	for _, value := range []string{
		"<!doctype html>",
		`href="/assets/app.css"`,
		`src="/assets/app.js"`,
		`href="/accounts" aria-current="page"`,
		`aria-label="Primary navigation"`,
		"No accounts yet.",
	} {
		if !strings.Contains(body.String(), value) {
			t.Fatalf("page missing %q: %s", value, body.String())
		}
	}
}

func TestRegisterRoutesServesLocalUIAssets(t *testing.T) {
	mux := http.NewServeMux()
	webui.RegisterRoutes(mux)

	for _, test := range []struct {
		path, contentType, content string
	}{
		{path: "/assets/app.css", contentType: "text/css", content: "--color-bg"},
		{path: "/assets/app.js", contentType: "text/javascript", content: "shouldSwap"},
		{path: "/assets/htmx.min.js", contentType: "text/javascript", content: "htmx"},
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
