package http

import (
	"net/http"

	"github.com/suljis/fin/internal/delivery/http/handlers"
	httpSwagger "github.com/swaggo/http-swagger"
)

func registerRoutes(mux *http.ServeMux, dependencies *Dependencies) {
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("/", handlers.RootHandler())
	mux.HandleFunc("/health", handlers.HealthHandler())

	accountsHandler := handlers.NewAccountsHandler(dependencies)
	mux.HandleFunc("POST /v1/accounts", accountsHandler.HandleCreateAccount())
	mux.HandleFunc("GET /v1/accounts", accountsHandler.HandleList())
	mux.HandleFunc("GET /v1/accounts/{uuid}", accountsHandler.HandleGetByUUID())
	mux.HandleFunc("PATCH /v1/accounts/{uuid}", accountsHandler.HandleUpdate())
	mux.HandleFunc("POST /v1/accounts/{uuid}/archive", accountsHandler.HandleArchive())
	mux.HandleFunc("POST /v1/accounts/{uuid}/unarchive", accountsHandler.HandleUnarchive())
	mux.HandleFunc("DELETE /v1/accounts/{uuid}", accountsHandler.HandleDelete())

	mux.HandleFunc("GET /v1/currencies", handlers.NewCurrenciesHandler(dependencies).HandleList())
}
