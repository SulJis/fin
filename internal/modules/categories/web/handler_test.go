package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/categories"
	categoriesweb "github.com/suljis/fin/internal/modules/categories/web"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/pagination"
)

type categoryServiceFake struct {
	createdName string
	createdType string
	items       []categories.Category
}

func (f *categoryServiceFake) Create(
	_ context.Context,
	_ uuid.UUID,
	name, categoryType string,
) (uuid.UUID, error) {
	f.createdName, f.createdType = name, categoryType
	return uuid.New(), nil
}

func (f *categoryServiceFake) List(
	context.Context,
	uuid.UUID,
	pagination.Page,
) (pagination.Result[categories.Category], error) {
	return pagination.Result[categories.Category]{Items: f.items, Page: pagination.New(1, 10)}, nil
}

func (*categoryServiceFake) Update(context.Context, uuid.UUID, uuid.UUID, string, string) error {
	return nil
}
func (*categoryServiceFake) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

func TestCategoriesPageRendersTypeSelector(t *testing.T) {
	service := &categoryServiceFake{
		items: []categories.Category{{ID: uuid.New(), Name: "Food", Type: categories.Expense}},
	}
	response := serveCategory(newCategoryMux(service), http.MethodGet, "/categories", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	for _, value := range []string{
		`<select name="type"`, `value="income"`, `value="expense"`, "Food",
	} {
		if !strings.Contains(response.Body.String(), value) {
			t.Fatalf("page missing %q: %s", value, response.Body.String())
		}
	}
	if strings.Contains(response.Body.String(), "@typeSelect") {
		t.Fatalf("page contains an unrendered type selector: %s", response.Body.String())
	}
}

func TestCreateCategorySubmitsSelectedType(t *testing.T) {
	service := &categoryServiceFake{}
	response := serveCategory(newCategoryMux(service), http.MethodPost, "/categories", url.Values{
		"name": {"Salary"}, "type": {"income"},
	}.Encode())
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/categories" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	if service.createdName != "Salary" || service.createdType != "income" {
		t.Fatalf("unexpected create input: %q, %q", service.createdName, service.createdType)
	}
}

func newCategoryMux(service *categoryServiceFake) *http.ServeMux {
	mux := http.NewServeMux()
	categoriesweb.NewHandler(service, service).RegisterRoutes(mux)
	return mux
}

func serveCategory(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	request = request.WithContext(
		identity.WithPrincipal(request.Context(), identity.Principal{UserID: uuid.New()}),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
