package api

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

func ParseUUIDParam(r *http.Request, paramName string) (uuid.UUID, bool) {
	uuidStr := r.PathValue(paramName)
	uuidValue, err := uuid.Parse(uuidStr)
	if err != nil {
		return uuid.Nil, false
	}
	return uuidValue, true
}

func ParsePaginationQueryParams(r *http.Request) pagination.Page {
	page := pagination.DefaultPage
	pageSize := pagination.DefaultPageSize

	pageStr := r.URL.Query().Get("page")
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	pageSizeStr := r.URL.Query().Get("page_size")
	if pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	return pagination.New(page, pageSize)
}
