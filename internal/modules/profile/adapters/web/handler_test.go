package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	identity "github.com/suljis/fin/internal/modules/identity/queries"
	"github.com/suljis/fin/internal/modules/profile"
	profileweb "github.com/suljis/fin/internal/modules/profile/adapters/web"
)

type serviceFake struct{ current profile.View }

func (f serviceFake) Get(context.Context, uuid.UUID) (profile.View, error) {
	return f.current, nil
}

func (f serviceFake) Update(
	context.Context,
	uuid.UUID,
	profile.Update,
) (profile.View, error) {
	return f.current, nil
}

func TestProfilePageRendersDocumentAndHTMXFragment(t *testing.T) {
	userID := uuid.New()
	service := serviceFake{current: profile.View{
		UserID: userID, Email: "user@example.com", DisplayName: "Ada",
	}}
	handler := profileweb.NewHandler(service, service)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	full := serve(mux, userID, false)
	if full.Code != http.StatusOK || !strings.Contains(full.Body.String(), "<!doctype html>") ||
		!strings.Contains(full.Body.String(), "Ada") {
		t.Fatalf("unexpected page: %d %s", full.Code, full.Body.String())
	}
	fragment := serve(mux, userID, true)
	if fragment.Code != http.StatusOK ||
		strings.Contains(fragment.Body.String(), "<!doctype html>") ||
		!strings.Contains(fragment.Body.String(), `id="profile-content"`) {
		t.Fatalf("unexpected fragment: %d %s", fragment.Code, fragment.Body.String())
	}
}

func serve(handler http.Handler, userID uuid.UUID, htmx bool) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/profile", nil)
	request = request.WithContext(identity.WithPrincipal(request.Context(), identity.Principal{
		UserID: userID, Email: "user@example.com",
	}))
	if htmx {
		request.Header.Set("HX-Request", "true")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
