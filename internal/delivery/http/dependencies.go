package http

import "net/http"

type RouteRegistrar interface {
	RegisterRoutes(*http.ServeMux)
}

type Middleware func(http.Handler) http.Handler

type Dependencies struct {
	routes      []RouteRegistrar
	middlewares []Middleware
}

func NewDependencies(routes ...RouteRegistrar) *Dependencies {
	return &Dependencies{routes: routes}
}

func (d *Dependencies) Use(middleware ...Middleware) {
	d.middlewares = append(d.middlewares, middleware...)
}
