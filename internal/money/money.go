package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrInvalidAmount       = errors.New("amount must be positive with at most two decimal places")
	ErrInvalidSignedAmount = errors.New("amount must have at most two decimal places")
)

type Money struct {
	cents    int64
	currency string
}

func New(cents int64, currency string) (Money, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if cents <= 0 || currency == "" {
		return Money{}, ErrInvalidAmount
	}
	return Money{cents: cents, currency: currency}, nil
}

func Parse(amount, currency string) (Money, error) {
	value := strings.TrimSpace(amount)
	if value == "" || strings.HasPrefix(value, "-") || strings.HasPrefix(value, "+") {
		return Money{}, ErrInvalidAmount
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" || (len(parts) == 2 && len(parts[1]) > 2) {
		return Money{}, ErrInvalidAmount
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 {
		return Money{}, ErrInvalidAmount
	}
	fraction := int64(0)
	if len(parts) == 2 {
		if parts[1] == "" {
			return Money{}, ErrInvalidAmount
		}
		fractionText := parts[1] + strings.Repeat("0", 2-len(parts[1]))
		fraction, err = strconv.ParseInt(fractionText, 10, 64)
		if err != nil {
			return Money{}, ErrInvalidAmount
		}
	}
	if whole > (int64(^uint64(0)>>1)-fraction)/100 {
		return Money{}, ErrInvalidAmount
	}
	return New(whole*100+fraction, currency)
}

func ParseSignedCents(amount string) (int64, error) {
	value := strings.TrimSpace(amount)
	if value == "" {
		return 0, ErrInvalidSignedAmount
	}
	sign := int64(1)
	if strings.HasPrefix(value, "-") {
		sign, value = -1, strings.TrimPrefix(value, "-")
	} else if strings.HasPrefix(value, "+") {
		value = strings.TrimPrefix(value, "+")
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" ||
		(len(parts) == 2 && (parts[1] == "" || len(parts[1]) > 2)) {
		return 0, ErrInvalidSignedAmount
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 {
		return 0, ErrInvalidSignedAmount
	}
	fraction := int64(0)
	if len(parts) == 2 {
		fraction, err = strconv.ParseInt(parts[1]+strings.Repeat("0", 2-len(parts[1])), 10, 64)
		if err != nil {
			return 0, ErrInvalidSignedAmount
		}
	}
	if whole > (int64(^uint64(0)>>1)-fraction)/100 {
		return 0, ErrInvalidSignedAmount
	}
	return sign * (whole*100 + fraction), nil
}

func (m Money) Cents() int64     { return m.cents }
func (m Money) Currency() string { return m.currency }
func (m Money) String() string   { return fmt.Sprintf("%d.%02d", m.cents/100, m.cents%100) }
