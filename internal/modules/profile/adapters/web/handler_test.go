package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	identitycommands "github.com/suljis/fin/internal/modules/identity/commands"
	identity "github.com/suljis/fin/internal/modules/identity/queries"
	"github.com/suljis/fin/internal/modules/profile"
	profileweb "github.com/suljis/fin/internal/modules/profile/adapters/web"
)

type serviceFake struct{ current profile.View }

type passwordServiceFake struct {
	err             error
	called          bool
	userID          uuid.UUID
	currentPassword string
	newPassword     string
}

func (f *passwordServiceFake) ChangePassword(
	_ context.Context,
	userID uuid.UUID,
	currentPassword, newPassword string,
) error {
	f.called = true
	f.userID = userID
	f.currentPassword = currentPassword
	f.newPassword = newPassword
	return f.err
}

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
	handler := profileweb.NewHandler(service, service, &passwordServiceFake{})
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	full := serve(mux, userID, false)
	if full.Code != http.StatusOK || !strings.Contains(full.Body.String(), "<!doctype html>") ||
		!strings.Contains(full.Body.String(), "Ada") ||
		!strings.Contains(full.Body.String(), `id="profile-content" class="page"`) ||
		strings.Contains(full.Body.String(), `id="profile-content" class="page page--narrow"`) ||
		!strings.Contains(full.Body.String(), "Manage the identity shown") ||
		!strings.Contains(full.Body.String(), `autocomplete="given-name"`) ||
		!strings.Contains(full.Body.String(), `aria-describedby="avatar-url-help"`) ||
		!strings.Contains(full.Body.String(), `action="/profile/password"`) ||
		!strings.Contains(full.Body.String(), `autocomplete="current-password"`) ||
		!strings.Contains(full.Body.String(), "signs you out on every device") ||
		!strings.Contains(full.Body.String(), "Local Fin database") {
		t.Fatalf("unexpected page: %d %s", full.Code, full.Body.String())
	}
	fragment := serve(mux, userID, true)
	if fragment.Code != http.StatusOK ||
		strings.Contains(fragment.Body.String(), "<!doctype html>") ||
		!strings.Contains(fragment.Body.String(), `id="profile-content"`) {
		t.Fatalf("unexpected fragment: %d %s", fragment.Code, fragment.Body.String())
	}
}

func TestChangePasswordValidatesFieldsWithoutEchoingPasswords(t *testing.T) {
	userID := uuid.New()
	service := serviceFake{current: profile.View{UserID: userID, Email: "user@example.com"}}
	passwords := &passwordServiceFake{}
	handler := profileweb.NewHandler(service, service, passwords)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	response := postPassword(mux, userID, true, url.Values{
		"current_password": {"secret-current"},
		"new_password":     {"short"},
		"confirm_password": {"different-secret"},
	})
	body := response.Body.String()
	if response.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(body, `id="profile-content"`) ||
		strings.Contains(body, "<!doctype html>") ||
		!strings.Contains(body, "Use 8 to 72 characters.") ||
		!strings.Contains(body, "Passwords do not match.") ||
		strings.Contains(body, "secret-current") || strings.Contains(body, "different-secret") {
		t.Fatalf("unexpected validation response: %d %s", response.Code, body)
	}
	if passwords.called {
		t.Fatal("did not expect invalid form to call password command")
	}
}

func TestChangePasswordMapsIncorrectCurrentPassword(t *testing.T) {
	userID := uuid.New()
	service := serviceFake{current: profile.View{UserID: userID, Email: "user@example.com"}}
	passwords := &passwordServiceFake{err: identitycommands.ErrInvalidCurrentPassword}
	handler := profileweb.NewHandler(service, service, passwords)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	response := postPassword(mux, userID, true, validPasswordForm())
	if response.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(response.Body.String(), "Current password is incorrect.") {
		t.Fatalf("unexpected invalid-current-password response: %d %s", response.Code, response.Body.String())
	}
}

func TestChangePasswordRedirectsToLoginForNormalAndHTMXRequests(t *testing.T) {
	userID := uuid.New()
	service := serviceFake{current: profile.View{UserID: userID, Email: "user@example.com"}}
	for _, htmx := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal", true: "htmx"}[htmx], func(t *testing.T) {
			passwords := &passwordServiceFake{}
			handler := profileweb.NewHandler(service, service, passwords)
			mux := http.NewServeMux()
			handler.RegisterRoutes(mux)

			response := postPassword(mux, userID, htmx, validPasswordForm())
			if passwords.userID != userID || passwords.currentPassword != "current-password" ||
				passwords.newPassword != "replacement-password" {
				t.Fatalf("unexpected command input: %+v", passwords)
			}
			if htmx {
				if response.Code != http.StatusOK ||
					response.Header().Get("HX-Redirect") != "/login?password_changed=1" {
					t.Fatalf("unexpected HTMX redirect: %d %+v", response.Code, response.Header())
				}
				return
			}
			if response.Code != http.StatusSeeOther ||
				response.Header().Get("Location") != "/login?password_changed=1" {
				t.Fatalf("unexpected normal redirect: %d %+v", response.Code, response.Header())
			}
		})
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

func postPassword(
	handler http.Handler,
	userID uuid.UUID,
	htmx bool,
	form url.Values,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/profile/password", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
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

func validPasswordForm() url.Values {
	return url.Values{
		"current_password": {"current-password"},
		"new_password":     {"replacement-password"},
		"confirm_password": {"replacement-password"},
	}
}
