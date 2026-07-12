package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteProblemIncludesRequestID(t *testing.T) {
	t.Parallel()

	requestID := NewRequestID()
	ctx := WithRequestID(t.Context(), requestID)
	res := httptest.NewRecorder()

	WriteProblem(
		ctx,
		res,
		http.StatusBadRequest,
		"BAD_REQUEST",
		ProblemTypeAboutBlank,
		ProblemTitleBadRequest,
		"boom",
	)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status code: %d", res.Code)
	}

	var problem Problem
	if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil {
		t.Fatalf("unmarshal problem response: %v", err)
	}
	if problem.RequestID != requestID {
		t.Fatalf("expected request_id %q, got %q", requestID, problem.RequestID)
	}
}
