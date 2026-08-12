package money_test

import (
	"errors"
	"testing"

	"github.com/suljis/fin/internal/money"
)

func TestParseStoresExactCents(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input   string
		cents   int64
		display string
	}{
		{"1", 100, "1.00"}, {"1.2", 120, "1.20"}, {"1.23", 123, "1.23"}, {"0.01", 1, "0.01"},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			value, err := money.Parse(test.input, "usd")
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if value.Cents() != test.cents || value.String() != test.display || value.Currency() != "USD" {
				t.Fatalf("Parse() = (%d, %q, %q)", value.Cents(), value.String(), value.Currency())
			}
		})
	}
}

func TestParseRejectsInvalidAmounts(t *testing.T) {
	t.Parallel()
	for _, input := range []string{
		"", "0", "0.00", "-1", "+1", ".5", "1.", "1.234", "one", "999999999999999999",
	} {
		if _, err := money.Parse(input, "USD"); !errors.Is(err, money.ErrInvalidAmount) {
			t.Errorf("Parse(%q) error = %v", input, err)
		}
	}
}

func TestParseSignedCents(t *testing.T) {
	t.Parallel()
	for input, want := range map[string]int64{"0": 0, "12.34": 1234, "-12.34": -1234, "+1.2": 120} {
		got, err := money.ParseSignedCents(input)
		if err != nil || got != want {
			t.Errorf("ParseSignedCents(%q) = %d, %v; want %d", input, got, err, want)
		}
	}
	for _, input := range []string{"", ".5", "1.", "1.234", "one"} {
		if _, err := money.ParseSignedCents(input); !errors.Is(err, money.ErrInvalidSignedAmount) {
			t.Errorf("ParseSignedCents(%q) error = %v", input, err)
		}
	}
}
