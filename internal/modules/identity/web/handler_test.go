package web_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/modules/identity"
	identityweb "github.com/suljis/fin/internal/modules/identity/web"
)

type serviceFake struct {
	token     string
	principal identity.Principal
	err       error
}

var systemClock = clock.SourceFunc(clock.Now)

func (f serviceFake) Register(context.Context, string, string, string, string) (string, error) {
	return f.token, f.err
}

func (f serviceFake) Login(context.Context, string, string, string, string) (string, error) {
	return f.token, f.err
}

func (f serviceFake) Authenticate(context.Context, string) (identity.Principal, error) {
	return f.principal, f.err
}
func (f serviceFake) Logout(context.Context, string) error { return f.err }

func TestLoginSetsOpaqueCookieAndRedirectsHTMX(t *testing.T) {
	handler := identityweb.NewHandler(
		serviceFake{token: "opaque"},
		serviceFake{},
		time.Hour,
		true,
		systemClock,
	)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	form := url.Values{"email": {"user@example.com"}, "password": {"password"}}.Encode()
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK || response.Header().Get("HX-Redirect") != "/" {
		t.Fatalf("unexpected redirect: %d %v", response.Code, response.Header())
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "opaque" ||
		!cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatalf("unexpected cookie: %+v", cookies)
	}
}

func TestAuthenticationMiddlewareProtectsAppRoutes(t *testing.T) {
	handler := identityweb.NewHandler(
		serviceFake{},
		serviceFake{err: identity.ErrUnauthenticated},
		time.Hour,
		false,
		systemClock,
	)
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	protected := handler.AuthenticationMiddleware(next)
	request := httptest.NewRequest(http.MethodGet, "/accounts", nil)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	rootRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	rootResponse := httptest.NewRecorder()
	protected.ServeHTTP(rootResponse, rootRequest)
	if rootResponse.Code != http.StatusSeeOther ||
		rootResponse.Header().Get("Location") != "/login" {
		t.Fatalf("root overview was not protected: %d %v", rootResponse.Code, rootResponse.Header())
	}

	publicRequest := httptest.NewRequest(http.MethodGet, "/login", nil)
	publicResponse := httptest.NewRecorder()
	protected.ServeHTTP(publicResponse, publicRequest)
	if publicResponse.Code != http.StatusNoContent {
		t.Fatalf("public login was blocked: %d", publicResponse.Code)
	}
}

func TestAuthenticationMiddlewareReturnsJSONProblemForAPI(t *testing.T) {
	handler := identityweb.NewHandler(serviceFake{}, serviceFake{}, time.Hour, false, systemClock)
	protected := handler.AuthenticationMiddleware(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
	))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized ||
		response.Header().Get("Content-Type") != "application/problem+json" ||
		!strings.Contains(response.Body.String(), `"code":"UNAUTHENTICATED"`) {
		t.Fatalf("unexpected API response: %d %s", response.Code, response.Body.String())
	}
}

func TestAuthenticationMiddlewareRejectsCrossSiteMutation(t *testing.T) {
	handler := identityweb.NewHandler(serviceFake{}, serviceFake{}, time.Hour, false, systemClock)
	protected := handler.AuthenticationMiddleware(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
	))
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("expected cross-site request to be forbidden, got %d", response.Code)
	}
}

func TestInvalidCredentialsRenderSafeFragment(t *testing.T) {
	handler := identityweb.NewHandler(
		serviceFake{
			err: errors.New("database secret"),
		},
		serviceFake{},
		time.Hour,
		false,
		systemClock,
	)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusInternalServerError ||
		strings.Contains(response.Body.String(), "database secret") ||
		strings.Contains(response.Body.String(), "<!doctype html>") {
		t.Fatalf("unexpected error fragment: %d %s", response.Code, response.Body.String())
	}
}

func TestRegistrationValidationRendersFieldErrorsForHTMX(t *testing.T) {
	tests := []struct {
		name, message string
		err           error
	}{
		{name: "email", err: identity.ErrInvalidEmail, message: "Enter a valid email address."},
		{
			name:    "duplicate",
			err:     identity.ErrEmailExists,
			message: "An account with that email already exists.",
		},
		{name: "password", err: identity.ErrInvalidPassword, message: "Use 8 to 72 characters."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := identityweb.NewHandler(
				serviceFake{err: test.err}, serviceFake{}, time.Hour, false, systemClock,
			)
			mux := http.NewServeMux()
			handler.RegisterRoutes(mux)
			form := url.Values{
				"email": {"person@example.com"}, "password": {"password"},
			}.Encode()
			request := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(form))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			request.Header.Set("HX-Request", "true")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != http.StatusUnprocessableEntity ||
				strings.Contains(response.Body.String(), "<!doctype html>") ||
				!strings.Contains(response.Body.String(), `id="identity-content"`) ||
				!strings.Contains(response.Body.String(), `value="person@example.com"`) ||
				!strings.Contains(response.Body.String(), test.message) {
				t.Fatalf(
					"unexpected validation fragment: %d %s",
					response.Code,
					response.Body.String(),
				)
			}
		})
	}
}

func TestRegisterPageUsesSimplifiedPasswordRule(t *testing.T) {
	handler := identityweb.NewHandler(serviceFake{}, serviceFake{}, time.Hour, false, systemClock)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	request := httptest.NewRequest(http.MethodGet, "/register", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `minlength="8"`) ||
		!strings.Contains(response.Body.String(), `maxlength="72"`) ||
		strings.Contains(response.Body.String(), "at least 12") {
		t.Fatalf("unexpected registration form: %d %s", response.Code, response.Body.String())
	}
}

func TestLoginPageConfirmsPasswordChange(t *testing.T) {
	handler := identityweb.NewHandler(serviceFake{}, serviceFake{}, time.Hour, false, systemClock)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	request := httptest.NewRequest(http.MethodGet, "/login?password_changed=1", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK ||
		!strings.Contains(
			response.Body.String(),
			"Password changed. Sign in with your new password.",
		) ||
		!strings.Contains(response.Body.String(), `class="alert alert--success" role="status"`) {
		t.Fatalf("unexpected password-changed notice: %d %s", response.Code, response.Body.String())
	}
}
