package memory

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/domain/account"
	"github.com/suljis/fin/internal/domain/currency"
	"github.com/suljis/fin/internal/query/readmodel"
)

type AccountQueryRepo struct {
	store *Store
}

func NewAccountQueryRepo(store *Store) *AccountQueryRepo {
	return &AccountQueryRepo{store: store}
}

func (r *AccountQueryRepo) GetByUUID(
	ctx context.Context,
	uuid uuid.UUID,
) (*readmodel.AccountView, error) {
	r.store.mu.RLock()
	a, ok := r.store.accounts[uuid]
	r.store.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("account not found, uuid=%s: %w", uuid, readmodel.RecordNotFound)
	}

	r.store.mu.RLock()
	c, ok := r.store.currencies[a.CurrencyUUID()]
	r.store.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf(
			"currency not found, uuid=%s: %w",
			a.CurrencyUUID(),
			readmodel.RecordNotFound,
		)
	}

	return r.buildAccountView(a, c), nil
}

func (r *AccountQueryRepo) List(
	ctx context.Context,
	page, pageSize int,
) (readmodel.AccountList, error) {
	if page < 0 || pageSize <= 0 {
		return readmodel.AccountList{}, fmt.Errorf(
			"invalid pagination: page=%d pageSize=%d",
			page,
			pageSize,
		)
	}

	r.store.mu.RLock()
	accounts := make([]readmodel.AccountView, 0, len(r.store.accounts))
	for _, a := range r.store.accounts {
		c, ok := r.store.currencies[a.CurrencyUUID()]
		cv := readmodel.CurrencyView{}
		if ok {
			cv = readmodel.CurrencyView{Name: c.Name, Symbol: c.Symbol, Code: c.Code}
		}
		accounts = append(accounts, readmodel.AccountView{
			UUID:     a.UUID(),
			Name:     a.Name(),
			Currency: cv,
		})
	}
	total := len(accounts)
	r.store.mu.RUnlock()

	start := min((page-1)*pageSize, total)
	end := min(start+pageSize, total)
	accountSlice := accounts[start:end]

	return readmodel.AccountList{
		Accounts: accountSlice,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (r *AccountQueryRepo) buildAccountView(
	a account.Account,
	accCurrency currency.Currency,
) *readmodel.AccountView {
	return &readmodel.AccountView{
		UUID: a.UUID(),
		Name: a.Name(),
		Currency: readmodel.CurrencyView{
			Name:   accCurrency.Name,
			Symbol: accCurrency.Symbol,
			Code:   accCurrency.Code,
		},
	}
}
