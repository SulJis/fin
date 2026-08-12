package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/delivery/http/api"
	"github.com/suljis/fin/internal/modules/categories"
	identity "github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/pagination"
)

type Commands interface {
	Create(context.Context, uuid.UUID, string, string) (uuid.UUID, error)
	Update(context.Context, uuid.UUID, uuid.UUID, string, string) error
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}
type Queries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (categories.Category, error)
	List(
		context.Context,
		uuid.UUID,
		pagination.Page,
	) (pagination.Result[categories.Category], error)
}
type Handler struct {
	commands Commands
	queries  Queries
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/categories", h.create)
	mux.HandleFunc("GET /api/v1/categories", h.list)
	mux.HandleFunc("GET /api/v1/categories/{uuid}", h.get)
	mux.HandleFunc("PATCH /api/v1/categories/{uuid}", h.update)
	mux.HandleFunc("DELETE /api/v1/categories/{uuid}", h.delete)
}

type request struct {
	Name string `json:"name"`
	Type string `json:"type"`
}
type view struct {
	ID   uuid.UUID       `json:"id"`
	Name string          `json:"name"`
	Type categories.Type `json:"type"`
}

// create godoc
// @Summary Create category
// @Tags categories
// @Router /categories [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	user, ok := principal(r, w)
	if !ok {
		return
	}
	req, err := api.DecodeRequstBody[request](r)
	if err != nil {
		problem(r, w, 400, "INVALID_REQUEST", "Invalid request.")
		return
	}
	id, err := h.commands.Create(r.Context(), user, req.Name, req.Type)
	if err != nil {
		writeError(r, w, err)
		return
	}
	item, err := h.queries.Get(r.Context(), user, id)
	if err != nil {
		writeError(r, w, err)
		return
	}
	w.Header().Set("Location", "/api/v1/categories/"+id.String())
	api.Created(r.Context(), w, toView(item))
}

// list godoc
// @Summary List categories
// @Tags categories
// @Router /categories [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, ok := principal(r, w)
	if !ok {
		return
	}
	list, err := h.queries.List(r.Context(), user, api.ParsePaginationQueryParams(r))
	if err != nil {
		writeError(r, w, err)
		return
	}
	items := make([]view, len(list.Items))
	for i, item := range list.Items {
		items[i] = toView(item)
	}
	api.OK(r.Context(), w, api.NewCollection(items, list.Page.Number, list.Page.Size, list.Total))
}

// get godoc
// @Summary Get category
// @Tags categories
// @Router /categories/{uuid} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	user, id, ok := ids(r, w)
	if !ok {
		return
	}
	item, err := h.queries.Get(r.Context(), user, id)
	if err != nil {
		writeError(r, w, err)
		return
	}
	api.OK(r.Context(), w, toView(item))
}

// update godoc
// @Summary Update category
// @Tags categories
// @Router /categories/{uuid} [patch]
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	user, id, ok := ids(r, w)
	if !ok {
		return
	}
	req, err := api.DecodeRequstBody[request](r)
	if err != nil {
		problem(r, w, 400, "INVALID_REQUEST", "Invalid request.")
		return
	}
	if err = h.commands.Update(r.Context(), user, id, req.Name, req.Type); err != nil {
		writeError(r, w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// delete godoc
// @Summary Delete category
// @Tags categories
// @Router /categories/{uuid} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	user, id, ok := ids(r, w)
	if !ok {
		return
	}
	if err := h.commands.Delete(r.Context(), user, id); err != nil {
		writeError(r, w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func principal(r *http.Request, w http.ResponseWriter) (uuid.UUID, bool) {
	p, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		problem(r, w, 401, "UNAUTHENTICATED", "Authentication required.")
		return uuid.Nil, false
	}
	return p.UserID, true
}

func ids(r *http.Request, w http.ResponseWriter) (uuid.UUID, uuid.UUID, bool) {
	user, ok := principal(r, w)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("uuid"))
	if err != nil {
		problem(r, w, 400, "INVALID_CATEGORY", "Invalid category ID.")
		return uuid.Nil, uuid.Nil, false
	}
	return user, id, true
}
func toView(c categories.Category) view { return view{ID: c.ID, Name: c.Name, Type: c.Type} }
func writeError(r *http.Request, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, categories.ErrInvalidName), errors.Is(err, categories.ErrInvalidType):
		problem(r, w, 400, "INVALID_CATEGORY", err.Error())
	case errors.Is(err, categories.ErrNotFound):
		problem(r, w, 404, "CATEGORY_NOT_FOUND", "Category not found.")
	case errors.Is(err, categories.ErrConflict):
		problem(r, w, 409, "CATEGORY_CONFLICT", "Category already exists or is referenced.")
	default:
		problem(r, w, 500, "INTERNAL_ERROR", "An unexpected error occurred.")
	}
}

func problem(r *http.Request, w http.ResponseWriter, status int, code, detail string) {
	api.WriteProblem(r.Context(), w, status, code, "about:blank", http.StatusText(status), detail)
}
