package http

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/suljis/fin/internal/delivery/http/handlers"
)

func registerRoutes(mux *http.ServeMux, dependencies *Dependencies) {
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("GET /{$}", handlers.RootHandler())
	mux.HandleFunc("/health", handlers.HealthHandler())

	for _, feature := range dependencies.features {
		feature.RegisterRoutes(mux)
	}
}
