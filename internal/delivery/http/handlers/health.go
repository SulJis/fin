package handlers

import (
	"net/http"

	"github.com/suljis/fin/internal/delivery/http/api"
)

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		api.OK(r.Context(), w, HealthResponse{Status: "ok"})
	}
}
