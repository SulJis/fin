package handlers

import (
	"net/http"

	"github.com/suljis/fin/internal/delivery/http/api"
)

const rootWelcomeMessage = "Welcome to the Fin API."

func RootHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		api.OKMessage(r.Context(), w, rootWelcomeMessage)
	}
}
