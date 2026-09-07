package investments_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/investments"
)

func TestETFValueRoundsFractionalQuantityToMinorUnits(t *testing.T) {
	value, err := investments.ETFValue("1.2345", 12345)
	if err != nil {
		t.Fatal(err)
	}
	if value != 15240 {
		t.Fatalf("value = %d, want 15240", value)
	}
}

func TestAccruedInterestUsesACT365AndHalfUpRounding(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.July, 2, 0, 0, 0, 0, time.UTC)
	value, err := investments.AccruedInterest(100_000, "10", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if value != 4986 {
		t.Fatalf("interest = %d, want 4986", value)
	}
}

func TestGenerateScheduleIncludesStubInterestAndRedemptionAtMaturity(t *testing.T) {
	opened := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	maturity := time.Date(2026, time.July, 31, 0, 0, 0, 0, time.UTC)
	position := investments.Position{ID: uuid.New(), UserID: uuid.New(), Type: investments.Deposit, OpenedOn: opened, MaturityOn: &maturity, PrincipalCents: 100_000, AnnualRate: "10", PaymentFrequencyMonths: 12}
	payments, err := investments.GenerateSchedule(position, opened, uuid.New)
	if err != nil {
		t.Fatal(err)
	}
	if len(payments) != 2 {
		t.Fatalf("payments = %+v, want interest and redemption", payments)
	}
	if payments[0].Kind != investments.Interest || !payments[0].DueOn.Equal(maturity) || payments[1].Kind != investments.Redemption {
		t.Fatalf("unexpected schedule: %+v", payments)
	}
}

func TestGenerateScheduleCompoundsCapitalizedDepositInterest(t *testing.T) {
	opened := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	maturity := time.Date(2028, time.January, 1, 0, 0, 0, 0, time.UTC)
	position := investments.Position{ID: uuid.New(), UserID: uuid.New(), Type: investments.Deposit, OpenedOn: opened, MaturityOn: &maturity, PrincipalCents: 100_000, AnnualRate: "10", PaymentFrequencyMonths: 12, CapitalizesInterest: true}

	payments, err := investments.GenerateSchedule(position, opened, uuid.New)
	if err != nil {
		t.Fatalf("generate schedule: %v", err)
	}
	if len(payments) != 3 {
		t.Fatalf("payment count = %d, want 3", len(payments))
	}
	if payments[0].Kind != investments.Capitalization || payments[0].ExpectedCents != 10_000 {
		t.Fatalf("first capitalization = %#v", payments[0])
	}
	if payments[1].Kind != investments.Capitalization || payments[1].ExpectedCents != 11_000 {
		t.Fatalf("second capitalization = %#v", payments[1])
	}
	if payments[2].Kind != investments.Redemption || payments[2].ExpectedCents != 121_000 {
		t.Fatalf("redemption = %#v", payments[2])
	}
}
