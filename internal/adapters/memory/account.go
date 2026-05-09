package memory

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/domain/account"
)

type AccountRepository struct {
	store *Store
}

func NewAccountRepository(store *Store) *AccountRepository {
	return &AccountRepository{store: store}
}

func (r *AccountRepository) Add(ctx context.Context, account *account.Account) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.accounts[account.UUID()] = *account
	return nil
}

func (r *AccountRepository) FindByUUID(ctx context.Context, uuid uuid.UUID) (*account.Account, error) {
	r.store.mu.RLock()
	a, ok := r.store.accounts[uuid]
	r.store.mu.RUnlock()
	if ok {
		copy := a
		return &copy, nil
	}
	return nil, fmt.Errorf("account not found by UUID in object mapping: %w", account.ErrAccountNotFound)
}

func (r *AccountRepository) FindByName(ctx context.Context, name string) (*account.Account, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	for _, a := range r.store.accounts {
		if a.Name() == name {
			copy := a
			return &copy, nil
		}
	}
	return nil, fmt.Errorf("account not found by name in object mapping: %w", account.ErrAccountNotFound)
}

func (r *AccountRepository) Save(ctx context.Context, account *account.Account) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.accounts[account.UUID()] = *account
	return nil
}
