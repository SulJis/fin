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
		`class="sidebar-profile"`,
		"No accounts yet.",
	} {
		if !strings.Contains(body.String(), value) {
			t.Fatalf("page missing %q: %s", value, body.String())
		}
	}
	if strings.Contains(body.String(), `class="topbar"`) {
		t.Fatalf("app shell unexpectedly rendered a top header: %s", body.String())
	}
}

func TestBreadcrumbPageHeaderKeepsTopLevelTitleSemantic(t *testing.T) {
	var body bytes.Buffer
	err := webui.BreadcrumbPageHeader("", "", "Accounts", false, webui.DrawerLink("New account", "/accounts/new", true)).Render(context.Background(), &body)
	if err != nil {
		t.Fatalf("render breadcrumb page header: %v", err)
	}

	for _, value := range []string{
		`<nav class="breadcrumb" aria-label="Breadcrumb"><ol><li aria-current="page">Accounts</li></ol></nav>`,
		`<h1 class="visually-hidden">Accounts</h1>`,
		`class="button button--primary" href="/accounts/new"`,
	} {
		if !strings.Contains(body.String(), value) {
			t.Fatalf("breadcrumb page header missing %q: %s", value, body.String())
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
