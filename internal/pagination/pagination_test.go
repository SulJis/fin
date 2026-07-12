package pagination_test

import (
	"testing"

	"github.com/suljis/fin/internal/pagination"
)

func TestNewNormalizesPageBounds(t *testing.T) {
	page := pagination.New(0, 1000)
	if page.Number != pagination.DefaultPage || page.Size != pagination.MaxPageSize {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestPageOffset(t *testing.T) {
	if got := pagination.New(3, 20).Offset(); got != 40 {
		t.Fatalf("expected offset 40, got %d", got)
	}
}
