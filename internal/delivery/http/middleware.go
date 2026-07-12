package http

import (
	"net/http"

	"github.com/suljis/fin/internal/delivery/http/api"
	"github.com/suljis/fin/pkg/logging"
)

// RequestIDHandler generates a unique request ID for every request, stores it
// in the context, and sets the X-Request-ID response header. It must be the
// outermost middleware so that all downstream handlers can read the ID.
func RequestIDHandler(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := api.NewRequestID()
		ctx := api.WithRequestID(r.Context(), requestID)
		w.Header().Set(api.HeaderRequestID, requestID)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

// LoggingHandler logs each inbound request. It reads the request ID from the
// context, so RequestIDHandler must wrap it.
func LoggingHandler(handler http.Handler, logger logging.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := api.RequestIDFromContext(r.Context())
		requestLogger := logger.With("request_id", requestID)
		requestLogger.InfoContext(
			r.Context(),
			"request received",
			"method",
			r.Method,
			"url",
			r.URL.Path,
		)
		handler.ServeHTTP(w, r)
	})
}
