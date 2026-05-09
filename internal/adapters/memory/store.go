package memory

import (
	"sync"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/domain/account"
	"github.com/suljis/fin/internal/domain/currency"
)

type Store struct {
	mu sync.RWMutex

	accounts   map[uuid.UUID]account.Account
	currencies map[uuid.UUID]currency.Currency
}

func NewStore() *Store {
	return &Store{
		accounts:   make(map[uuid.UUID]account.Account),
		currencies: make(map[uuid.UUID]currency.Currency),
	}
}
