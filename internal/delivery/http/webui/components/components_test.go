package components_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/suljis/fin/internal/delivery/http/webui/components"
)

func TestAppPageRendersSharedDocumentAndActiveNavigation(t *testing.T) {
	var body bytes.Buffer
	err := components.AppPage(
		"Accounts — Fin",
		components.NavigationAccounts,
		components.EmptyState("No accounts yet."),
	).Render(context.Background(), &body)
	if err != nil {
		t.Fatalf("render app page: %v", err)
	}

	for _, value := range []string{
		"<!doctype html>",
		`href="/assets/app.css?v=20260811.8"`,
		`src="/assets/app.js?v=20260811.8"`,
		`href="/accounts" aria-current="page"`,
		`aria-label="Primary navigation"`,
		`class="sidebar-profile"`,
		`id="shortcut-dialog"`,
		`<kbd>Ctrl</kbd> / <kbd>⌘</kbd> <kbd>Enter</kbd>`,
		"No accounts yet.",
	} {
		if !strings.Contains(body.String(), value) {
			t.Fatalf("page missing %q: %s", value, body.String())
		}
	}
	if strings.Contains(body.String(), `class="topbar"`) {
		t.Fatalf("app shell unexpectedly rendered a top header: %s", body.String())
	}
	if strings.Contains(body.String(), `<kbd>/</kbd> Search`) {
		t.Fatalf("app shell advertises an unavailable search shortcut: %s", body.String())
	}
}

func TestPageHeadingRendersTopLevelIdentityWithoutBreadcrumb(t *testing.T) {
	var body bytes.Buffer
	err := components.PageHeading(
		"Accounts",
		"Balances and activity for the accounts you own.",
		nil,
		nil,
		components.DrawerLink("New account", "/accounts/new", true),
	).Render(context.Background(), &body)
	if err != nil {
		t.Fatalf("render top-level page heading: %v", err)
	}

	for _, value := range []string{
		`<h1>Accounts</h1>`,
		`<p class="page-description">Balances and activity for the accounts you own.</p>`,
		`class="button button--primary" href="/accounts/new"`,
	} {
		if !strings.Contains(body.String(), value) {
			t.Fatalf("top-level page heading missing %q: %s", value, body.String())
		}
	}
	if strings.Contains(body.String(), `aria-label="Breadcrumb"`) {
		t.Fatalf("top-level page heading unexpectedly rendered a breadcrumb: %s", body.String())
	}
}

func TestPageHeadingRendersNestedPathAndVisibleTitle(t *testing.T) {
	var body bytes.Buffer
	err := components.PageHeading(
		"Cash",
		"",
		[]components.BreadcrumbItem{{Label: "Accounts", Href: "/accounts"}},
		components.StatusBadge("Active", "positive"),
		nil,
	).Render(context.Background(), &body)
	if err != nil {
		t.Fatalf("render nested page heading: %v", err)
	}

	for _, value := range []string{
		`<nav class="breadcrumb" aria-label="Breadcrumb"><ol>` +
			`<li><a href="/accounts">Accounts</a></li>` +
			`<li aria-current="page">Cash</li></ol></nav>`,
		`<h1>Cash</h1>`,
		`<span class="badge badge--positive">Active</span>`,
	} {
		if !strings.Contains(body.String(), value) {
			t.Fatalf("nested page heading missing %q: %s", value, body.String())
		}
	}
}
