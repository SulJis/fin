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

func NewStore() (*Store, error) {
	currencies, err := getSeededCurrencies()
	if err != nil {
		return nil, err
	}
	return &Store{
		accounts:   make(map[uuid.UUID]account.Account),
		currencies: currencies,
	}, nil
}

func getSeededCurrencies() (map[uuid.UUID]currency.Currency, error) {
	dollar, err := currency.NewCurrency("US Dollar", "$", "USD")
	if err != nil {
		return nil, err
	}
	euro, err := currency.NewCurrency("Euro", "€", "EUR")
	if err != nil {
		return nil, err
	}
	hryvnia, err := currency.NewCurrency("Ukrainian Hryvnia", "₴", "UAH")
	if err != nil {
		return nil, err
	}
	currencies := []currency.Currency{
		*dollar,
		*euro,
		*hryvnia,
	}

	currencyMap := make(map[uuid.UUID]currency.Currency)
	for _, c := range currencies {
		currencyMap[c.UUID] = c
	}
	return currencyMap, nil
}
