package account

import (
	"context"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/query/readmodel"
)

type GetAccountQuery struct {
	UUID uuid.UUID
}

type ListAccountsQuery struct {
	Page     int
	PageSize int
}

type QueryRepo interface {
	List(ctx context.Context, page, pageSize int) (readmodel.AccountList, error)
	GetByUUID(ctx context.Context, uuid uuid.UUID) (*readmodel.AccountView, error)
}

type QueryHandler struct {
	queryRepo QueryRepo
}

func NewQueryHandler(queryRepo QueryRepo) *QueryHandler {
	return &QueryHandler{queryRepo: queryRepo}
}

func (h *QueryHandler) GetAccountByUUID(ctx context.Context, query GetAccountQuery) (*readmodel.AccountView, error) {
	account, err := h.queryRepo.GetByUUID(ctx, query.UUID)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (h *QueryHandler) ListAccounts(ctx context.Context, query ListAccountsQuery) (readmodel.AccountList, error) {
	return h.queryRepo.List(ctx, query.Page, query.PageSize)
}
