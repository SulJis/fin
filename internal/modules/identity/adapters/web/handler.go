package web

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/delivery/http/api"
	"github.com/suljis/fin/internal/modules/identity"
	identityqueries "github.com/suljis/fin/internal/modules/identity/queries"
)

const CookieName = "fin_session"

type Commands interface {
	Register(context.Context, string, string, string, string) (string, error)
	Login(context.Context, string, string, string, string) (string, error)
	Logout(context.Context, string) error
}

type Queries interface {
	Authenticate(context.Context, string) (identityqueries.Principal, error)
}

type Handler struct {
	commands Commands
	queries  Queries
	ttl      time.Duration
	secure   bool
	clock    clock.Source
}

type formData struct {
	Email         string
	Error         string
	Notice        string
	EmailError    string
	PasswordError string
}

func NewHandler(commands Commands, queries Queries, ttl time.Duration, secure bool, clock clock.Source) *Handler {
	return &Handler{commands: commands, queries: queries, ttl: ttl, secure: secure, clock: clock}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /login", h.loginPage)
	mux.HandleFunc("POST /login", h.login)
	mux.HandleFunc("GET /register", h.registerPage)
	mux.HandleFunc("POST /register", h.register)
	mux.HandleFunc("POST /logout", h.logout)
}

func (h *Handler) AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isCrossSiteMutation(r) {
			h.render(
				w, r, http.StatusForbidden,
				errorPage(), errorContent(),
			)
			return
		}
		if !requiresAuthentication(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(CookieName)
		if err != nil {
			if strings.HasPrefix(r.URL.Path, "/api/v1/") {
				api.WriteProblem(r.Context(), w, http.StatusUnauthorized, "UNAUTHENTICATED", "about:blank", "Unauthorized", "Authentication required.")
				return
			}
			h.redirectToLogin(w, r)
			return
		}
		principal, err := h.queries.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, identity.ErrUnauthenticated) {
				h.clearCookie(w)
				if strings.HasPrefix(r.URL.Path, "/api/v1/") {
					api.WriteProblem(r.Context(), w, http.StatusUnauthorized, "UNAUTHENTICATED", "about:blank", "Unauthorized", "Authentication required.")
					return
				}
				h.redirectToLogin(w, r)
				return
			}
			h.writeError(w, r)
			return
		}
		next.ServeHTTP(w, r.WithContext(identityqueries.WithPrincipal(r.Context(), principal)))
	})
}

func isCrossSiteMutation(r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions ||
		strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "cross-site")
}

func requiresAuthentication(path string) bool {
	if strings.HasPrefix(path, "/api/v1/") {
		return true
	}
	return path != "/" && path != "/login" && path != "/register" && path != "/health" &&
		!strings.HasPrefix(path, "/assets/") && !strings.HasPrefix(path, "/swagger/")
}

func (h *Handler) loginPage(w http.ResponseWriter, r *http.Request) {
	data := formData{}
	if r.URL.Query().Get("password_changed") == "1" {
		data.Notice = "Password changed. Sign in with your new password."
	}
	h.render(w, r, http.StatusOK, loginPage(data), loginForm(data))
}

func (h *Handler) registerPage(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, http.StatusOK, registerPage(formData{}), registerForm(formData{}))
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	token, err := h.commands.Login(
		r.Context(), email, r.FormValue("password"), r.UserAgent(), clientIP(r),
	)
	if err != nil {
		if errors.Is(err, identity.ErrInvalidCredentials) {
			data := formData{Email: email, Error: "Email or password is incorrect."}
			h.render(w, r, http.StatusUnprocessableEntity, loginPage(data), loginForm(data))
			return
		}
		h.writeError(w, r)
		return
	}
	h.setCookie(w, token)
	h.redirect(w, r, "/accounts")
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	token, err := h.commands.Register(
		r.Context(), email, r.FormValue("password"), r.UserAgent(), clientIP(r),
	)
	if err != nil {
		data := formData{Email: email}
		switch {
		case errors.Is(err, identity.ErrEmailExists):
			data.EmailError = "An account with that email already exists."
		case errors.Is(err, identity.ErrInvalidEmail):
			data.EmailError = "Enter a valid email address."
		case errors.Is(err, identity.ErrInvalidPassword):
			data.PasswordError = "Use 8 to 72 characters."
		default:
			h.writeError(w, r)
			return
		}
		h.render(w, r, http.StatusUnprocessableEntity, registerPage(data), registerForm(data))
		return
	}
	h.setCookie(w, token)
	h.redirect(w, r, "/profile")
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(CookieName); err == nil {
		if err = h.commands.Logout(r.Context(), cookie.Value); err != nil {
			h.writeError(w, r)
			return
		}
	}
	h.clearCookie(w)
	h.redirect(w, r, "/login")
}

func (h *Handler) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: token, Path: "/", HttpOnly: true, Secure: h.secure,
		SameSite: http.SameSiteLaxMode, Expires: h.clock.Now().UTC().Add(h.ttl),
		MaxAge: int(h.ttl.Seconds()),
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Path: "/", HttpOnly: true, Secure: h.secure,
		SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request, target string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (h *Handler) redirectToLogin(w http.ResponseWriter, r *http.Request) {
	h.redirect(w, r, "/login")
}

func (h *Handler) render(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	page templ.Component,
	fragment templ.Component,
) {
	if r.Header.Get("HX-Request") == "true" {
		page = fragment
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = page.Render(r.Context(), w)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, http.StatusInternalServerError, errorPage(), errorContent())
}

func clientIP(r *http.Request) string {
	forwardedFor := strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0]
	if value := strings.TrimSpace(forwardedFor); value != "" {
		return value
	}
	if value := strings.TrimSpace(r.Header.Get("X-Real-IP")); value != "" {
		return value
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func validationState(message string) string {
	if message != "" {
		return "true"
	}
	return "false"
}

func errorReference(id, message string) string {
	if message != "" {
		return id
	}
	return ""
}
