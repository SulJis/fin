package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/categories"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/pagination"
)

const pageSize = 10

type Commands interface {
	Create(context.Context, uuid.UUID, string, string) (uuid.UUID, error)
	Update(context.Context, uuid.UUID, uuid.UUID, string, string) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}
type Queries interface {
	List(
		context.Context,
		uuid.UUID,
		pagination.Page,
	) (pagination.Result[categories.Category], error)
}
type (
	Handler struct {
		commands Commands
		queries  Queries
	}
	pageData struct {
		Categories        []categories.Category
		Name, Type, Error string
		Page              int
		HasNext           bool
	}
)

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /categories", h.list)
	mux.HandleFunc("POST /categories", h.create)
	mux.HandleFunc("POST /categories/{uuid}/update", h.update)
	mux.HandleFunc("POST /categories/{uuid}/delete", h.delete)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) { h.show(w, r, "", "", "", 200) }
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, 401, "Authentication required.")
		return
	}
	name, categoryType := r.FormValue("name"), r.FormValue("type")
	if _, err := h.commands.Create(r.Context(), userID, name, categoryType); err != nil {
		h.failure(w, r, name, categoryType, err)
		return
	}
	h.success(w, r)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Category not found.")
		return
	}
	if err := h.commands.Update(
		r.Context(),
		userID,
		id,
		r.FormValue("name"),
		r.FormValue("type"),
	); err != nil {
		h.failure(w, r, "", "", err)
		return
	}
	h.success(w, r)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := ids(r)
	if !ok {
		h.status(w, r, 404, "Category not found.")
		return
	}
	if err := h.commands.Delete(r.Context(), userID, id); err != nil {
		h.failure(w, r, "", "", err)
		return
	}
	h.success(w, r)
}

func (h *Handler) show(
	w http.ResponseWriter,
	r *http.Request,
	name, categoryType, message string,
	status int,
) {
	userID, ok := principal(r)
	if !ok {
		h.status(w, r, 401, "Authentication required.")
		return
	}
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page := pagination.New(number, pageSize)
	list, err := h.queries.List(r.Context(), userID, page)
	if err != nil {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	data := pageData{
		Categories: list.Items,
		Name:       name,
		Type:       categoryType,
		Error:      message,
		Page:       page.Number,
		HasNext:    page.Offset()+len(list.Items) < list.Total,
	}
	component := templ.Component(categoriesPage(data))
	if r.Header.Get("HX-Request") == "true" {
		component = categoriesContent(data)
	}
	render(w, r, status, component)
}

func (h *Handler) failure(
	w http.ResponseWriter,
	r *http.Request,
	name, categoryType string,
	err error,
) {
	status, message := 422, err.Error()
	if errors.Is(err, categories.ErrConflict) {
		status, message = 409, "Category already exists or is referenced."
	} else if errors.Is(err, categories.ErrNotFound) {
		h.status(w, r, 404, "Category not found.")
		return
	} else if !errors.Is(err, categories.ErrInvalidName) &&
		!errors.Is(err, categories.ErrInvalidType) {
		h.status(w, r, 500, "An unexpected error occurred.")
		return
	}
	h.show(w, r, name, categoryType, message, status)
}

func (h *Handler) success(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, "/categories", http.StatusSeeOther)
		return
	}
	h.show(w, r, "", "", "", 200)
}

func principal(r *http.Request) (uuid.UUID, bool) {
	p, ok := identity.PrincipalFromContext(r.Context())
	return p.UserID, ok
}

func ids(r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := principal(r)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("uuid"))
	return userID, id, err == nil
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request, status int, message string) {
	render(w, r, status, statusPage(status, message))
}

func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = component.Render(r.Context(), w)
}

func categoryPageURL(show bool, page int) string {
	if !show {
		return ""
	}
	return fmt.Sprintf("/categories?page=%d", page)
}
