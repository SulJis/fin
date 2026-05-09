package money

import (
	"fmt"

	"github.com/google/uuid"
)

type Money struct {
	amountInCents int64
	currencyUUID  uuid.UUID
}

func NewMoney(amount int64, currencyUUID uuid.UUID) Money {
	return Money{
		amountInCents: amount,
		currencyUUID:  currencyUUID,
	}
}

func (m *Money) AmountInCents() int64 {
	return m.amountInCents
}

func (m *Money) Amount() float64 {
	return float64(m.amountInCents) / 100
}

func (m *Money) CurrencyUUID() uuid.UUID {
	return m.currencyUUID
}

func (m *Money) Add(otherM Money) (Money, error) {
	if m.currencyUUID != otherM.currencyUUID {
		return Money{}, ErrCurrenciesDoNotMatch
	}

	newAmount := m.amountInCents + otherM.amountInCents
	return NewMoney(newAmount, m.currencyUUID), nil
}

func (m *Money) String() string {
	return fmt.Sprintf("%d %s", m.amountInCents, m.currencyUUID.String())
}
