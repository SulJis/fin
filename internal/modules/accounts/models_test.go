package accounts_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
)

func TestNewNormalizesAccountInput(t *testing.T) {
	now := time.Date(2026, time.July, 11, 10, 0, 0, 0, time.UTC)
	account, err := accounts.New(uuid.New(), "  Cash  ", " usd ", now)
	if err != nil {
		t.Fatal(err)
	}
	if account.Name() != "Cash" || account.CurrencyCode() != "USD" {
		t.Fatalf("unexpected account: %q %q", account.Name(), account.CurrencyCode())
	}
}

func TestNewRejectsBlankFields(t *testing.T) {
	for _, test := range []struct {
		name, code string
		want       error
	}{
		{name: " ", code: "USD", want: accounts.ErrInvalidName},
		{name: "Cash", code: " ", want: accounts.ErrInvalidCurrency},
	} {
		_, err := accounts.New(uuid.New(), test.name, test.code, time.Now())
		if !errors.Is(err, test.want) {
			t.Fatalf("expected %v, got %v", test.want, err)
		}
	}
}

func TestAccountLifecycleBehavior(t *testing.T) {
	now := time.Date(2026, time.July, 11, 10, 0, 0, 0, time.UTC)
	account, _ := accounts.New(uuid.New(), "Cash", "USD", now)
	later := now.Add(time.Hour)
	if err := account.Rename(" Reserve ", later); err != nil {
		t.Fatal(err)
	}
	account.Archive(later)
	if account.Name() != "Reserve" || account.ArchivedAt() == nil {
		t.Fatal("behavior not applied")
	}
	account.Unarchive(later.Add(time.Hour))
	if account.ArchivedAt() != nil {
		t.Fatal("expected unarchived account")
	}
}
