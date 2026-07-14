package api

import (
	"context"

	"github.com/suljis/fin/internal/id"
)

const HeaderRequestID = "X-Request-ID"

type contextKey string

const requestIDContextKey contextKey = "request_id"

func NewRequestID() string {
	return id.New().String()
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDContextKey, requestID)
}

func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey).(string)
	return requestID
}
