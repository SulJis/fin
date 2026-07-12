package http

import "net/http"

type RouteRegistrar interface {
	RegisterRoutes(*http.ServeMux)
}

type Dependencies struct{ features []RouteRegistrar }

func NewDependencies(features ...RouteRegistrar) *Dependencies {
	return &Dependencies{features: features}
}
