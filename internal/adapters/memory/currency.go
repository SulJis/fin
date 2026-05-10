package memory

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/domain/currency"
)

type CurrencyRepository struct {
	store *Store
}

func NewCurrencyRepository(store *Store) *CurrencyRepository {
	return &CurrencyRepository{store: store}
}

func (r *CurrencyRepository) Add(ctx context.Context, accCurrency *currency.Currency) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.currencies[accCurrency.UUID] = *accCurrency
	return nil
}

func (r *CurrencyRepository) FindByUUID(ctx context.Context, currencyUUID uuid.UUID) (*currency.Currency, error) {
	r.store.mu.RLock()
	accCurrency, ok := r.store.currencies[currencyUUID]
	r.store.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("currency not found by UUID in object mapping: %w", currency.ErrCurrencyNotFound)
	}

	copy := accCurrency
	return &copy, nil
}

func (r *CurrencyRepository) FindByCode(ctx context.Context, code string) (*currency.Currency, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	normalizedCode := strings.TrimSpace(strings.ToUpper(code))
	for _, accCurrency := range r.store.currencies {
		if strings.ToUpper(accCurrency.Code) == normalizedCode {
			copy := accCurrency
			return &copy, nil
		}
	}

	return nil, fmt.Errorf("currency not found by code in object mapping: %w", currency.ErrCurrencyNotFound)
}
