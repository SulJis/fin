package currency

import "errors"

var (
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrCurrencyNotFound = errors.New("currency not found")
)
