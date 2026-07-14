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
	err := components.BreadcrumbPageHeader("", "", "Accounts", false, components.DrawerLink("New account", "/accounts/new", true)).Render(context.Background(), &body)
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
