package investments

import (
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
)

const decimalPlaces = 12

func ParseDecimal(value string) (*big.Rat, string, error) {
	value = strings.TrimSpace(value)
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" ||
		strings.HasPrefix(value, "+") || strings.HasPrefix(value, "-") ||
		(len(parts) == 2 && (parts[1] == "" || len(parts[1]) > decimalPlaces)) {
		return nil, "", ErrInvalidInput
	}
	digits := parts[0]
	fractionDigits := 0
	if len(parts) == 2 {
		digits += parts[1]
		fractionDigits = len(parts[1])
	}
	numerator, ok := new(big.Int).SetString(digits, 10)
	if !ok || numerator.Sign() <= 0 {
		return nil, "", ErrInvalidInput
	}
	denominator := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(fractionDigits)), nil)
	normalized := strings.TrimLeft(parts[0], "0")
	if normalized == "" {
		normalized = "0"
	}
	if len(parts) == 2 {
		fraction := strings.TrimRight(parts[1], "0")
		if fraction != "" {
			normalized += "." + fraction
		}
	}
	return new(big.Rat).SetFrac(numerator, denominator), normalized, nil
}

func multiplyCents(cents int64, factor *big.Rat) (int64, error) {
	value := new(big.Rat).Mul(new(big.Rat).SetInt64(cents), factor)
	numerator := value.Num()
	denominator := value.Denom()
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, denominator, remainder)
	if new(big.Int).Lsh(remainder, 1).Cmp(denominator) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsInt64() || quotient.Sign() < 0 {
		return 0, ErrInvalidInput
	}
	return quotient.Int64(), nil
}

func ETFValue(quantity string, priceCents int64) (int64, error) {
	q, _, err := ParseDecimal(quantity)
	if err != nil || priceCents <= 0 {
		return 0, ErrInvalidInput
	}
	return multiplyCents(priceCents, q)
}

func AccruedInterest(principalCents int64, annualRate string, from, to time.Time) (int64, error) {
	if !to.After(from) {
		return 0, nil
	}
	rate, _, err := ParseDecimal(annualRate)
	if err != nil || principalCents <= 0 {
		return 0, ErrInvalidInput
	}
	duration := to.UTC().Truncate(24 * time.Hour).Sub(from.UTC().Truncate(24 * time.Hour))
	days := int64(duration / (24 * time.Hour))
	factor := new(big.Rat).Mul(rate, new(big.Rat).SetFrac(big.NewInt(days), big.NewInt(365)))
	factor.Quo(factor, big.NewRat(100, 1))
	return multiplyCents(principalCents, factor)
}

func GenerateSchedule(position Position, now time.Time, ids func() uuid.UUID) ([]Payment, error) {
	if position.MaturityOn == nil || position.PaymentFrequencyMonths <= 0 {
		return nil, nil
	}
	base := position.PrincipalCents
	kind := Interest
	if position.Type == Deposit && position.CapitalizesInterest {
		kind = Capitalization
	}
	if position.Type == OVDP {
		quantity, _, err := ParseDecimal(position.Quantity)
		if err != nil {
			return nil, err
		}
		base, err = multiplyCents(position.FaceValueCents, quantity)
		if err != nil {
			return nil, err
		}
		kind = Coupon
	}
	payments := make([]Payment, 0)
	periodStart := position.OpenedOn
	for periodStart.Before(*position.MaturityOn) {
		due := addMonthsClamped(periodStart, position.PaymentFrequencyMonths)
		if due.After(*position.MaturityOn) {
			due = *position.MaturityOn
		}
		amount, err := AccruedInterest(base, position.AnnualRate, periodStart, due)
		if err != nil {
			return nil, err
		}
		if amount > 0 {
			payments = append(payments, Payment{
				ID: ids(), UserID: position.UserID, PositionID: position.ID,
				Kind: kind, DueOn: due, ExpectedCents: amount, Source: "generated",
				CreatedAt: now, UpdatedAt: now,
			})
			if kind == Capitalization {
				base += amount
			}
		}
		periodStart = due
	}
	redemptionBase := base
	if position.Type == OVDP {
		quantity, _, _ := ParseDecimal(position.Quantity)
		redemptionBase, _ = multiplyCents(position.FaceValueCents, quantity)
	}
	payments = append(payments, Payment{
		ID: ids(), UserID: position.UserID, PositionID: position.ID,
		Kind: Redemption, DueOn: *position.MaturityOn, ExpectedCents: redemptionBase,
		Source: "generated", CreatedAt: now, UpdatedAt: now,
	})
	return payments, nil
}

func addMonthsClamped(value time.Time, months int) time.Time {
	targetMonth := value.Month() + time.Month(months)
	targetMonthStart := time.Date(value.Year(), targetMonth, 1, 0, 0, 0, 0, time.UTC)
	nextMonth := targetMonthStart.Month() + 1
	lastDay := time.Date(targetMonthStart.Year(), nextMonth, 0, 0, 0, 0, 0, time.UTC).Day()
	day := value.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(targetMonthStart.Year(), targetMonthStart.Month(), day, 0, 0, 0, 0, time.UTC)
}
