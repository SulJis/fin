package queries_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/modules/accounts/queries"
	"github.com/suljis/fin/internal/pagination"
)

type readRepositoryFake struct{ page pagination.Page }

func (f *readRepositoryFake) GetView(context.Context, uuid.UUID, uuid.UUID) (accounts.AccountView, error) {
	return accounts.AccountView{}, nil
}

func (f *readRepositoryFake) List(
	_ context.Context,
	_ uuid.UUID,
	_ accounts.Filter,
	page pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	f.page = page
	return pagination.Result[accounts.AccountView]{Page: page}, nil
}

func (f *readRepositoryFake) Position(context.Context, uuid.UUID) ([]accounts.CurrencyPosition, error) {
	return nil, nil
}

func (f *readRepositoryFake) PositionReport(context.Context, uuid.UUID, string, time.Time, time.Time, int) (accounts.PositionReport, error) {
	return accounts.PositionReport{}, nil
}

func TestQueryServicePassesSharedPageToReadRepository(t *testing.T) {
	repository := &readRepositoryFake{}
	page := pagination.New(2, 25)
	_, err := queries.NewService(repository).List(context.Background(), uuid.New(), accounts.Filter{}, page)
	if err != nil {
		t.Fatal(err)
	}
	if repository.page != page {
		t.Fatalf("unexpected page: %+v", repository.page)
	}
}
