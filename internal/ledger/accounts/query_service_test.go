package accounts_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/ledger/accounts"
	"github.com/suljis/fin/internal/pagination"
)

type readRepositoryFake struct{ page pagination.Page }

func (f *readRepositoryFake) GetView(context.Context, uuid.UUID) (accounts.AccountView, error) {
	return accounts.AccountView{}, nil
}

func (f *readRepositoryFake) List(
	_ context.Context,
	page pagination.Page,
) (pagination.Result[accounts.AccountView], error) {
	f.page = page
	return pagination.Result[accounts.AccountView]{Page: page}, nil
}

func TestQueryServicePassesSharedPageToReadRepository(t *testing.T) {
	repository := &readRepositoryFake{}
	page := pagination.New(2, 25)
	_, err := accounts.NewQueryService(repository).List(context.Background(), page)
	if err != nil {
		t.Fatal(err)
	}
	if repository.page != page {
		t.Fatalf("unexpected page: %+v", repository.page)
	}
}
