package api

import (
	"context"
	"encoding/json"
	"net/http"
)

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

type Collection[T any] struct {
	Items      []T        `json:"items"`
	Pagination Pagination `json:"pagination"`
}

func NewCollection[T any](items []T, page, pageSize, total int) Collection[T] {
	return Collection[T]{
		Items:      items,
		Pagination: Pagination{Page: page, PageSize: pageSize, Total: total},
	}
}

const (
	ContentTypeJSON        = "application/json"
	ContentTypeProblemJSON = "application/problem+json"
)

// Problem is an RFC 9457 problem details response.
type Problem struct {
	Code      string `json:"code,omitempty"       example:"INVALID_REQUEST_BODY"`
	Type      string `json:"type"                 example:"https://api.fin/errors/invalid"`
	Title     string `json:"title"                example:"Invalid request body"`
	Status    int    `json:"status"               example:"400"`
	Detail    string `json:"detail,omitempty"     example:"Request body must be valid JSON."`
	RequestID string `json:"request_id,omitempty" example:"9f7b8c0e-1234-4f9b-8fd1-7e6d3c2b1a90"`
}

// Response is the standard success envelope wrapping a typed data payload.
type Response[T any] struct {
	Data T `json:"data"`
}

// Ack is the standard body for operations that return no resource.
type Ack struct {
	Message string `json:"message" example:"ok"`
}

// OK writes a 200 JSON response with data wrapped in Response[T].
func OK[T any](ctx context.Context, w http.ResponseWriter, data T) {
	WriteData(ctx, w, http.StatusOK, data)
}

// Created writes a 201 JSON response with data wrapped in Response[T].
func Created[T any](ctx context.Context, w http.ResponseWriter, data T) {
	WriteData(ctx, w, http.StatusCreated, data)
}

func NoContent(ctx context.Context, w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// OKMessage writes a 200 JSON response with a plain acknowledgment message.
func OKMessage(ctx context.Context, w http.ResponseWriter, message string) {
	OK(ctx, w, Ack{Message: message})
}

// CreatedMessage writes a 201 JSON response with a plain acknowledgment message.
func CreatedMessage(ctx context.Context, w http.ResponseWriter, message string) {
	Created(ctx, w, Ack{Message: message})
}

// WriteData serializes data inside Response[T] and writes it with the given status.
func WriteData[T any](ctx context.Context, w http.ResponseWriter, status int, data T) {
	payload, err := json.Marshal(Response[T]{Data: data})
	if err != nil {
		writeMarshalFailure(ctx, w)
		return
	}

	writeJSON(w, status, ContentTypeJSON, payload)
}

// WriteErr writes a pre-built RFC 9457 problem details response.
func WriteErr(ctx context.Context, w http.ResponseWriter, p Problem) {
	WriteProblem(ctx, w, p.Status, p.Code, p.Type, p.Title, p.Detail)
}

// WriteProblem writes an RFC 9457 problem details response.
func WriteProblem(
	ctx context.Context,
	w http.ResponseWriter,
	status int,
	code, problemType, title, detail string,
) {
	payload, err := json.Marshal(Problem{
		Code:      code,
		Type:      problemType,
		Title:     title,
		Status:    status,
		Detail:    detail,
		RequestID: RequestIDFromContext(ctx),
	})
	if err != nil {
		writeMarshalFailure(ctx, w)
		return
	}

	writeJSON(w, status, ContentTypeProblemJSON, payload)
}

func writeMarshalFailure(ctx context.Context, w http.ResponseWriter) {
	payload, _ := json.Marshal(Problem{
		Code:      ErrorCodeResponseEncodingFailed,
		Type:      ProblemTypeAboutBlank,
		Title:     ProblemTitleResponseEncodingFailed,
		Status:    http.StatusInternalServerError,
		Detail:    ProblemDetailResponseEncodingFailed,
		RequestID: RequestIDFromContext(ctx),
	})

	writeJSON(w, http.StatusInternalServerError, ContentTypeProblemJSON, payload)
}

func writeJSON(w http.ResponseWriter, status int, contentType string, payload []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, _ = w.Write(append(payload, '\n'))
}
