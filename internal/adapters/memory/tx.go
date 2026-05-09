package memory

import (
	"context"
)

type TxManager struct{}

func NewTransactionManager(store *Store) *TxManager {
	return &TxManager{}
}

func (m *TxManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	result := fn(ctx)
	return result
}
