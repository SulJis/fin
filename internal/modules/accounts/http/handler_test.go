package http_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
	accountshttp "github.com/suljis/fin/internal/modules/accounts/http"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/pagination"
)

type commandFake struct{ err error }

func (f commandFake) Create(context.Context, uuid.UUID, accounts.CreateInput) (uuid.UUID, error) {
	return uuid.Nil, f.err
}

func (f commandFake) Update(context.Context, uuid.UUID, uuid.UUID, accounts.UpdateInput) error {
	return f.err
}
func (f commandFake) Archive(context.Context, uuid.UUID, uuid.UUID) error   { return f.err }
func (f commandFake) Unarchive(context.Context, uuid.UUID, uuid.UUID) error { return f.err }
func (f commandFake) Delete(context.Context, uuid.UUID, uuid.UUID) error    { return f.err }

type queryFake struct {
	err    error
	result pagination.Result[accounts.AccountView]
}

func (f queryFake) Get(context.Context, uuid.UUID, uuid.UUID) (accounts.AccountView, error) {
	return accounts.AccountView{}, f.err
}

func (f queryFake) List(
	context.Context,
	uuid.UUID,
	accounts.Filter,
	pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	return f.result, f.err
}

func TestListUsesSharedCollectionEnvelope(t *testing.T) {
	mux := http.NewServeMux()
	accountshttp.NewHandler(commandFake{}, queryFake{result: pagination.Result[accounts.AccountView]{
		Items: []accounts.AccountView{{UUID: uuid.New(), Name: "Cash"}},
		Total: 1,
		Page:  pagination.New(2, 20),
	}}).
		RegisterRoutes(mux)
	request := authenticated(
		httptest.NewRequest(http.MethodGet, "/api/v1/accounts?page=2&page_size=20", nil),
	)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
	fragments := []string{
		"\"items\"", "\"pagination\"", "\"page\":2", "\"page_size\":20", "\"total\":1",
	}
	for _, fragment := range fragments {
		if !strings.Contains(response.Body.String(), fragment) {
			t.Fatalf("response missing %s: %s", fragment, response.Body.String())
		}
	}
}

func TestConflictReturnsProblem409(t *testing.T) {
	mux := http.NewServeMux()
	accountshttp.NewHandler(commandFake{err: accounts.ErrConflict}, queryFake{}).RegisterRoutes(mux)
	path := "/api/v1/accounts/" + uuid.NewString() + "/archive"
	request := authenticated(httptest.NewRequest(http.MethodPost, path, nil))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", response.Code, response.Body.String())
	}
}

func TestInfrastructureFailureIsGeneric(t *testing.T) {
	mux := http.NewServeMux()
	queryService := queryFake{err: errors.New("secret database detail")}
	handler := accountshttp.NewHandler(commandFake{}, queryService)
	handler.RegisterRoutes(mux)
	request := authenticated(
		httptest.NewRequest(http.MethodGet, "/api/v1/accounts/"+uuid.NewString(), nil),
	)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", response.Code)
	}
	if body := response.Body.String(); body == "" ||
		strings.Contains(body, "secret database detail") {
		t.Fatalf("unsafe response: %s", body)
	}
}

func authenticated(request *http.Request) *http.Request {
	return request.WithContext(
		identity.WithPrincipal(request.Context(), identity.Principal{UserID: uuid.New()}),
	)
}
