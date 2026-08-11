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
	body := response.Body.String()
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
		!strings.Contains(body, `<title>Overview — Fin</title>`) ||
		!strings.Contains(body, `<link rel="stylesheet" href="/assets/app.css?v=20260809.3">`) ||
		!strings.Contains(body, `<body class="app-page">`) ||
		!strings.Contains(body, `class="app-shell"`) ||
		!strings.Contains(body, `aria-label="Primary navigation"`) ||
		!strings.Contains(body, `<main class="page overview-page" aria-label="Overview">`) ||
		!strings.Contains(body, `<header class="page-heading"><div class="page-heading-copy"><div class="page-title-row"><h1>Overview</h1>`) ||
		!strings.Contains(body, `class="page-description"`) ||
		!strings.Contains(body, `class="overview-reporting" aria-label="Reporting context"`) ||
		!strings.Contains(body, `Your position`) ||
		!strings.Contains(body, `Recent transactions`) ||
		!strings.Contains(body, `data-chart-period="1m"`) ||
		!strings.Contains(body, `src="/assets/d3.v7.9.0.min.js"`) ||
		!strings.Contains(body, `src="/assets/charts.js"`) ||
		!strings.Contains(body, `data-fin-position-chart`) ||
		strings.Contains(body, `<style>`) ||
		strings.Contains(body, `data-theme=`) ||
		strings.Contains(body, `class="main"`) {
		t.Fatalf("unexpected root response: %d %s", response.Code, body)
	}

	for _, href := range []string{
		`href="/" aria-current="page"`,
		`href="/accounts"`,
		`href="/transactions"`,
		`href="/transactions/new"`,
		`href="/categories"`,
		`href="/currencies"`,
		`href="/profile"`,
	} {
		if !strings.Contains(body, href) {
			t.Fatalf("root response missing working link %q: %s", href, body)
		}
	}

	for _, value := range []string{`class="interactive-row" data-row-link`, `class="row-link" href="/transactions"`, `class="row-open-control" href="/transactions" aria-label="Open ACME Corp — Salary"`, `class="interactive-surface" data-overview-page="1" href="/accounts"`} {
		if !strings.Contains(body, value) {
			t.Fatalf("root response missing row-selection contract %q: %s", value, body)
		}
	}

	for _, href := range []string{`href="#accounts"`, `href="#transactions"`, `href="#trends"`} {
		if strings.Contains(body, href) {
			t.Fatalf("root response retains obsolete mock link %q: %s", href, body)
		}
	}
}
