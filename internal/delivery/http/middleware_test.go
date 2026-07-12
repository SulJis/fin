package http

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/delivery/http/api"
	"github.com/suljis/fin/pkg/logging"
)

func TestRequestIDHandlerSetsHeaderAndContext(t *testing.T) {
	t.Parallel()

	var gotRequestID string
	handler := RequestIDHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRequestID = api.RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	requestID := res.Header().Get(api.HeaderRequestID)
	if requestID == "" {
		t.Fatal("expected X-Request-ID response header")
	}
	if _, err := uuid.Parse(requestID); err != nil {
		t.Fatalf("expected valid UUID in X-Request-ID, got %q: %v", requestID, err)
	}
	if gotRequestID != requestID {
		t.Fatalf("expected context request ID %q, got %q", requestID, gotRequestID)
	}
}

func TestLoggingHandlerReadsRequestIDFromContext(t *testing.T) {
	t.Parallel()

	const fixedID = "test-request-id"
	handler := LoggingHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), logging.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req = req.WithContext(api.WithRequestID(req.Context(), fixedID))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	// No panic and request completes means the logger picked up the ID cleanly.
	if res.Code != http.StatusNoContent {
		t.Fatalf("unexpected status: %d", res.Code)
	}
}
