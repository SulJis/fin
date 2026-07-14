package web

import (
	"context"
	"errors"
	"net/http"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	identity "github.com/suljis/fin/internal/modules/identity/queries"
	"github.com/suljis/fin/internal/modules/profile"
)

type Commands interface {
	Update(context.Context, uuid.UUID, profile.Update) (profile.View, error)
}
type Queries interface {
	Get(context.Context, uuid.UUID) (profile.View, error)
}

type Handler struct {
	commands Commands
	queries  Queries
}

type pageData struct {
	Profile profile.View
	Error   string
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /profile", h.get)
	mux.HandleFunc("POST /profile", h.update)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		h.writeStatus(w, r, http.StatusUnauthorized, "Sign in to view your profile.")
		return
	}
	current, err := h.queries.Get(r.Context(), principal.UserID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.render(w, r, http.StatusOK, pageData{Profile: current})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		h.writeStatus(w, r, http.StatusUnauthorized, "Sign in to update your profile.")
		return
	}
	update := profile.Update{
		FirstName: r.FormValue("first_name"), LastName: r.FormValue("last_name"),
		DisplayName: r.FormValue("display_name"), AvatarURL: r.FormValue("avatar_url"),
	}
	current, err := h.commands.Update(r.Context(), principal.UserID, update)
	if errors.Is(err, profile.ErrInvalid) {
		current = profile.View{
			UserID: principal.UserID, Email: principal.Email,
			FirstName: update.FirstName, LastName: update.LastName,
			DisplayName: update.DisplayName, AvatarURL: update.AvatarURL,
		}
		h.render(w, r, http.StatusUnprocessableEntity, pageData{
			Profile: current, Error: "Use valid names and an http or https avatar URL.",
		})
		return
	}
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.render(w, r, http.StatusOK, pageData{Profile: current})
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, profile.ErrNotFound) {
		h.writeStatus(w, r, http.StatusNotFound, "Profile not found.")
		return
	}
	h.writeStatus(w, r, http.StatusInternalServerError, "An unexpected error occurred.")
}

func (h *Handler) writeStatus(w http.ResponseWriter, r *http.Request, status int, message string) {
	component := templ.Component(statusPage(status, message))
	if r.Header.Get("HX-Request") == "true" {
		component = statusContent(status, message)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, status int, data pageData) {
	component := templ.Component(profilePage(data))
	if r.Header.Get("HX-Request") == "true" {
		component = profileContent(data)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}
