package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/projects"
	"github.com/suljis/fin/internal/pagination"
)

type Handler struct {
	commands   *projects.Commands
	queries    *projects.Queries
	currencies *currencies.Queries
}

func NewHandler(
	c *projects.Commands,
	q *projects.Queries,
	currencies *currencies.Queries,
) *Handler {
	return &Handler{c, q, currencies}
}

func (h *Handler) RegisterRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /projects", h.list)
	m.HandleFunc("GET /projects/new", h.form)
	m.HandleFunc("POST /projects", h.create)
	m.HandleFunc("GET /projects/{uuid}", h.detail)
	m.HandleFunc("GET /projects/{uuid}/edit", h.form)
	m.HandleFunc("POST /projects/{uuid}/update", h.update)
	m.HandleFunc("POST /projects/{uuid}/delete", h.delete)
	m.HandleFunc("POST /projects/{uuid}/items", h.saveItem)
	m.HandleFunc("POST /projects/{uuid}/items/{item}/update", h.saveItem)
	m.HandleFunc("POST /projects/{uuid}/items/{item}/delete", h.deleteItem)
	m.HandleFunc("POST /projects/{uuid}/links", h.link)
	m.HandleFunc("POST /projects/{uuid}/links/{transaction}/delete", h.unlink)
}

type pageData struct {
	Project              projects.View
	Projects             pagination.Result[projects.View]
	Items                pagination.Result[projects.Item]
	Activity, Candidates pagination.Result[projects.Activity]
	Currencies           []currencies.CurrencyView
	Input                projects.Input
	Form                 url.Values
	Error, Action        string
	Editing              bool
}

func user(r *http.Request) uuid.UUID {
	p, _ := identity.PrincipalFromContext(r.Context())
	return p.UserID
}
func projectID(r *http.Request) uuid.UUID { id, _ := uuid.Parse(r.PathValue("uuid")); return id }
func page(r *http.Request, key string) pagination.Page {
	n, _ := strconv.Atoi(r.URL.Query().Get(key))
	return pagination.New(n, 10)
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = c.Render(r.Context(), w)
}

func failure(w http.ResponseWriter, r *http.Request, err error) {
	status := 500
	message := "Unable to load projects. Please try again."
	if errors.Is(err, projects.ErrNotFound) {
		status = 404
		message = "Project or item not found."
	}
	render(w, r, status, errorPage(message))
}

func validation(err error) bool {
	return errors.Is(err, projects.ErrInvalidInput) || errors.Is(err, projects.ErrInvalidItem) ||
		errors.Is(err, projects.ErrInvalidTransaction) ||
		errors.Is(err, projects.ErrConflict)
}

func input(r *http.Request) projects.Input {
	return projects.Input{
		Name:         r.FormValue("name"),
		CurrencyCode: r.FormValue("currency"),
		Budget:       r.FormValue("budget"),
		MarginBelow:  r.FormValue("margin_below"),
		MarginAbove:  r.FormValue("margin_above"),
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	result, err := h.queries.List(r.Context(), user(r), page(r, "page"))
	if err != nil {
		failure(w, r, err)
		return
	}
	render(w, r, 200, listPage(pageData{Projects: result}))
}
func (h *Handler) form(w http.ResponseWriter, r *http.Request) { h.showForm(w, r, nil) }
func (h *Handler) showForm(w http.ResponseWriter, r *http.Request, formErr error) {
	d := pageData{
		Input:   projects.Input{MarginBelow: "0", MarginAbove: "0"},
		Action:  "/projects",
		Editing: projectID(r) != uuid.Nil,
	}
	if d.Editing {
		p, e := h.queries.Get(r.Context(), user(r), projectID(r))
		if e != nil {
			failure(w, r, e)
			return
		}
		d.Project = p
		d.Input = projects.Input{
			Name:         p.Name,
			CurrencyCode: p.CurrencyCode,
			Budget:       decimal(p.BudgetCents),
			MarginBelow:  decimal(p.MarginBelowCents),
			MarginAbove:  decimal(p.MarginAboveCents),
		}
		d.Action = path(p.ID) + "/update"
	}
	// Load every catalog page so creation never hides a valid currency.
	for n := 1; ; n++ {
		result, e := h.currencies.List(r.Context(), pagination.New(n, 100))
		if e != nil {
			failure(w, r, e)
			return
		}
		d.Currencies = append(d.Currencies, result.Items...)
		if n*100 >= result.Total {
			break
		}
	}
	status := 200
	if formErr != nil {
		status = 422
		d.Input = input(r)
		if d.Editing {
			d.Input.CurrencyCode = d.Project.CurrencyCode
		}
		d.Error = formErr.Error()
	}
	render(w, r, status, formPage(d))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	id, e := h.commands.Create(r.Context(), user(r), input(r))
	if e != nil {
		if validation(e) {
			h.showForm(w, r, e)
		} else {
			failure(w, r, e)
		}
		return
	}
	http.Redirect(w, r, path(id), http.StatusSeeOther)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	e := h.commands.Update(r.Context(), user(r), projectID(r), input(r))
	if e != nil {
		if validation(e) {
			h.showForm(w, r, e)
		} else {
			failure(w, r, e)
		}
		return
	}
	http.Redirect(w, r, path(projectID(r)), http.StatusSeeOther)
}
func (h *Handler) detail(w http.ResponseWriter, r *http.Request) { h.showDetail(w, r, nil) }
func (h *Handler) showDetail(w http.ResponseWriter, r *http.Request, formErr error) {
	d := pageData{Form: r.PostForm}
	var e error
	u, id := user(r), projectID(r)
	d.Project, e = h.queries.Get(r.Context(), u, id)
	if e != nil {
		failure(w, r, e)
		return
	}
	d.Items, e = h.queries.Items(r.Context(), u, id, page(r, "items_page"))
	if e != nil {
		failure(w, r, e)
		return
	}
	d.Activity, e = h.queries.Activity(r.Context(), u, id, page(r, "activity_page"))
	if e != nil {
		failure(w, r, e)
		return
	}
	d.Candidates, e = h.queries.Candidates(r.Context(), u, id, page(r, "candidates_page"))
	if e != nil {
		failure(w, r, e)
		return
	}
	status := 200
	if formErr != nil {
		d.Error = formErr.Error()
		status = 422
		if errors.Is(formErr, projects.ErrConflict) {
			status = 409
		}
	}
	render(w, r, status, detailPage(d))
}

func (h *Handler) result(w http.ResponseWriter, r *http.Request, e error) {
	if e != nil {
		if validation(e) {
			h.showDetail(w, r, e)
		} else {
			failure(w, r, e)
		}
		return
	}
	http.Redirect(w, r, path(projectID(r)), http.StatusSeeOther)
}

func (h *Handler) saveItem(w http.ResponseWriter, r *http.Request) {
	id := uuid.Nil
	var e error
	if r.PathValue("item") != "" {
		id, e = uuid.Parse(r.PathValue("item"))
		if e != nil {
			failure(w, r, projects.ErrNotFound)
			return
		}
	}
	h.result(
		w,
		r,
		h.commands.SaveItem(
			r.Context(),
			user(r),
			projectID(r),
			id,
			r.FormValue("item_name"),
			r.FormValue("price"),
		),
	)
}

func (h *Handler) deleteItem(w http.ResponseWriter, r *http.Request) {
	id, _ := uuid.Parse(r.PathValue("item"))
	h.result(w, r, h.commands.DeleteItem(r.Context(), user(r), projectID(r), id))
}

func (h *Handler) link(w http.ResponseWriter, r *http.Request) {
	id, _ := uuid.Parse(r.FormValue("transaction"))
	h.result(
		w,
		r,
		h.commands.Link(r.Context(), user(r), projectID(r), id, projects.Role(r.FormValue("role"))),
	)
}

func (h *Handler) unlink(w http.ResponseWriter, r *http.Request) {
	id, _ := uuid.Parse(r.PathValue("transaction"))
	h.result(w, r, h.commands.Unlink(r.Context(), user(r), projectID(r), id))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("confirm") != "yes" {
		h.result(w, r, projects.ErrInvalidInput)
		return
	}
	if e := h.commands.Delete(r.Context(), user(r), projectID(r)); e != nil {
		failure(w, r, e)
		return
	}
	http.Redirect(w, r, "/projects", http.StatusSeeOther)
}
func path(id uuid.UUID) string { return "/projects/" + id.String() }

func itemAction(d pageData, item string) string {
	return fmt.Sprintf("%s/items/%s/update?items_page=%d",
		path(d.Project.ID), item, d.Items.Page.Number)
}

func decimal(c int64) string {
	if c < 0 {
		return "-" + decimal(-c)
	}
	return fmt.Sprintf("%d.%02d", c/100, c%100)
}
func amount(c int64, code string) string { return decimal(c) + " " + code }
func pageURL(base, key string, p pagination.Page, total, delta int) string {
	next := p.Number + delta
	if next < 1 || (delta > 0 && p.Offset()+p.Size >= total) {
		return ""
	}
	return fmt.Sprintf("%s?%s=%d", base, key, next)
}

func itemValue(d pageData, i projects.Item, key string, fallback string) string {
	if d.Error != "" && d.Form.Get("item_id") == i.ID.String() {
		return d.Form.Get(key)
	}
	return fallback
}

func newItemValue(d pageData, key string) string {
	if d.Form.Get("item_id") == "" {
		return d.Form.Get(key)
	}
	return ""
}

func roleLabel(r projects.Role) string {
	switch r {
	case projects.Contribution:
		return "Contribution"
	case projects.Purchase:
		return "Purchase"
	default:
		return "Withdrawal"
	}
}
