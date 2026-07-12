package http

import "net/http"

type RouteRegistrar interface {
	RegisterRoutes(*http.ServeMux)
}

type Middleware func(http.Handler) http.Handler

type Dependencies struct {
	features    []RouteRegistrar
	middlewares []Middleware
}

func NewDependencies(features ...RouteRegistrar) *Dependencies {
	return &Dependencies{features: features}
}

func (d *Dependencies) Use(middleware ...Middleware) {
	d.middlewares = append(d.middlewares, middleware...)
}
