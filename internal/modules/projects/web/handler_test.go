package web

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/projects"
	"github.com/suljis/fin/internal/pagination"
)

func TestProjectDetailShowsAdvisoryBudgetAndWorkingForms(t *testing.T) {
	d := pageData{
		Project: projects.View{
			Project: projects.Project{
				ID:           uuid.New(),
				Name:         "PC <build>",
				CurrencyCode: "USD",
				BudgetCents:  10000,
			},
			ItemCount:    1,
			PlannedCents: 15000,
		},
		Form:       url.Values{"item_name": {"Graphics card"}, "price": {"bad"}},
		Error:      projects.ErrInvalidItem.Error(),
		Items:      pagination.Result[projects.Item]{Page: pagination.New(1, 10)},
		Activity:   pagination.Result[projects.Activity]{Page: pagination.New(1, 10)},
		Candidates: pagination.Result[projects.Activity]{Page: pagination.New(1, 10)},
	}
	var b bytes.Buffer
	if e := detailPage(d).Render(context.Background(), &b); e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{
		"<!doctype html>", "PC &lt;build&gt;", "exceed your upper budget margin", "Remaining funds",
		"No transactions linked", "value=\"Graphics card\"", "value=\"bad\"",
		"method=\"post\"", "name=\"confirm\"", "/projects",
	} {
		if !strings.Contains(strings.ToLower(b.String()), strings.ToLower(want)) {
			t.Errorf("missing %q", want)
		}
	}
}

type missingRepo struct{ projects.ReadRepository }

func (missingRepo) GetView(context.Context, uuid.UUID, uuid.UUID) (projects.View, error) {
	return projects.View{}, projects.ErrNotFound
}

func TestMissingProjectReturns404(t *testing.T) {
	h := NewHandler(nil, projects.NewQueries(missingRepo{}), nil)
	m := http.NewServeMux()
	h.RegisterRoutes(m)
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("GET", "/projects/"+uuid.NewString(), nil))
	if w.Code != 404 {
		t.Fatalf("status %d", w.Code)
	}
}

func TestItemEditRetainsItsPageAndSubmittedValues(t *testing.T) {
	item := projects.Item{ID: uuid.New(), Name: "Original", PriceCents: 100}
	d := pageData{
		Project: projects.View{Project: projects.Project{ID: uuid.New(), CurrencyCode: "USD"}},
		Items: pagination.Result[projects.Item]{
			Items: []projects.Item{item}, Total: 11, Page: pagination.New(2, 10),
		},
		Error: projects.ErrInvalidItem.Error(),
		Form: url.Values{
			"item_id": {item.ID.String()}, "item_name": {"Keep this edit"}, "price": {"bad"},
		},
	}
	var b bytes.Buffer
	if err := items(d).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/update?items_page=2", "Keep this edit", `value="bad"`} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}
