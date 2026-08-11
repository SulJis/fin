package web

import (
	"context"
	"errors"
	"net/http"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	identitycommands "github.com/suljis/fin/internal/modules/identity/commands"
	identity "github.com/suljis/fin/internal/modules/identity/queries"
	"github.com/suljis/fin/internal/modules/profile"
)

type Commands interface {
	Update(context.Context, uuid.UUID, profile.Update) (profile.View, error)
}
type Queries interface {
	Get(context.Context, uuid.UUID) (profile.View, error)
}
type PasswordCommands interface {
	ChangePassword(context.Context, uuid.UUID, string, string) error
}

type Handler struct {
	commands         Commands
	queries          Queries
	passwordCommands PasswordCommands
}

type pageData struct {
	Profile              profile.View
	Error                string
	PasswordFormError    string
	CurrentPasswordError string
	NewPasswordError     string
	ConfirmPasswordError string
}

func NewHandler(commands Commands, queries Queries, passwordCommands PasswordCommands) *Handler {
	return &Handler{
		commands: commands, queries: queries, passwordCommands: passwordCommands,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /profile", h.get)
	mux.HandleFunc("POST /profile", h.update)
	mux.HandleFunc("POST /profile/password", h.changePassword)
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		h.writeStatus(w, r, http.StatusUnauthorized, "Sign in to change your password.")
		return
	}
	current, err := h.queries.Get(r.Context(), principal.UserID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	currentPassword := r.FormValue("current_password")
	newPassword := r.FormValue("new_password")
	confirmPassword := r.FormValue("confirm_password")
	data := pageData{Profile: current}
	if currentPassword == "" {
		data.CurrentPasswordError = "Enter your current password."
	}
	if len(newPassword) < 8 || len(newPassword) > 72 {
		data.NewPasswordError = "Use 8 to 72 characters."
	}
	if confirmPassword == "" {
		data.ConfirmPasswordError = "Confirm your new password."
	} else if confirmPassword != newPassword {
		data.ConfirmPasswordError = "Passwords do not match."
	}
	if data.CurrentPasswordError != "" || data.NewPasswordError != "" ||
		data.ConfirmPasswordError != "" {
		data.PasswordFormError = "Check the highlighted password fields."
		h.render(w, r, http.StatusUnprocessableEntity, data)
		return
	}
	err = h.passwordCommands.ChangePassword(
		r.Context(), principal.UserID, currentPassword, newPassword,
	)
	switch {
	case errors.Is(err, identitycommands.ErrInvalidCurrentPassword):
		data.PasswordFormError = "Your password was not changed."
		data.CurrentPasswordError = "Current password is incorrect."
		h.render(w, r, http.StatusUnprocessableEntity, data)
		return
	case errors.Is(err, identitycommands.ErrInvalidPassword):
		data.PasswordFormError = "Your password was not changed."
		data.NewPasswordError = "Use 8 to 72 characters."
		h.render(w, r, http.StatusUnprocessableEntity, data)
		return
	case errors.Is(err, identitycommands.ErrPasswordUnchanged):
		data.PasswordFormError = "Your password was not changed."
		data.NewPasswordError = "Choose a password different from your current one."
		h.render(w, r, http.StatusUnprocessableEntity, data)
		return
	case err != nil:
		h.writeError(w, r, err)
		return
	}
	h.redirect(w, r, "/login?password_changed=1")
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

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request, target string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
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
