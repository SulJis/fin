package http

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/suljis/fin/internal/delivery/http/handlers"
	"github.com/suljis/fin/internal/delivery/http/webui"
)

func registerRoutes(mux *http.ServeMux, dependencies *Dependencies) {
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("GET /{$}", handlers.RootHandler())
	mux.HandleFunc("/health", handlers.HealthHandler())
	webui.RegisterRoutes(mux)

	for _, registrar := range dependencies.routes {
		registrar.RegisterRoutes(mux)
	}
}
