package projects

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/currencies"
)

type writeFake struct {
	WriteRepository
	project Project
	item    Item
	link    Link
	err     error
}

func (f *writeFake) Create(_ context.Context, p Project) error { f.project = p; return f.err }
func (f *writeFake) Get(_ context.Context, user, id uuid.UUID) (Project, error) {
	if user != f.project.UserID || id != f.project.ID {
		return Project{}, ErrNotFound
	}
	return f.project, f.err
}

func (f *writeFake) Update(
	_ context.Context,
	p Project,
) error {
	f.project = p
	return f.err
}
func (f *writeFake) SaveItem(_ context.Context, i Item, _ bool) error { f.item = i; return f.err }
func (f *writeFake) Link(_ context.Context, l Link) error             { f.link = l; return f.err }

type currencyFake struct{}

func (currencyFake) Get(_ context.Context, code string) (currencies.Currency, error) {
	if code != "USD" {
		return currencies.Currency{}, currencies.ErrNotFound
	}
	return currencies.Currency{Code: code}, nil
}

func commandFixture() (*Commands, *writeFake, uuid.UUID) {
	user := uuid.New()
	f := &writeFake{}
	return NewCommands(
		f,
		currencyFake{},
		id.GeneratorFunc(uuid.New),
		clock.SourceFunc(func() time.Time { return time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC) }),
	), f, user
}

func TestBudgetValidationAndFixedCurrency(t *testing.T) {
	c, f, u := commandFixture()
	p, e := c.Create(
		context.Background(),
		u,
		Input{
			Name:         " PC ",
			CurrencyCode: "usd",
			Budget:       "1500",
			MarginBelow:  "100",
			MarginAbove:  "200",
		},
	)
	if e != nil || f.project.Name != "PC" || f.project.BudgetCents != 150000 ||
		f.project.MarginAboveCents != 20000 {
		t.Fatalf("create: %+v %v", f.project, e)
	}
	if e = c.Update(
		context.Background(),
		u,
		p,
		Input{Name: "PC", CurrencyCode: "EUR", Budget: "1600"},
	); e != nil ||
		f.project.CurrencyCode != "USD" {
		t.Fatalf("currency changed: %+v %v", f.project, e)
	}
	if e = c.Update(
		context.Background(),
		uuid.New(),
		p,
		Input{Name: "Other", Budget: "1"},
	); !errors.Is(
		e,
		ErrNotFound,
	) {
		t.Fatalf("foreign update: %v", e)
	}
	for _, in := range []Input{
		{Name: "PC", CurrencyCode: "USD", Budget: "0"},
		{Name: "PC", CurrencyCode: "USD", Budget: "1", MarginBelow: "2"},
		{Name: "PC", CurrencyCode: "USD", Budget: "1", MarginAbove: "-1"},
		{Name: "PC", CurrencyCode: "USD", Budget: "92233720368547758.07", MarginAbove: "0.01"},
		{Name: "PC", CurrencyCode: "XXX", Budget: "1"},
		{Name: "PC", CurrencyCode: "USD", Budget: "1.001"},
	} {
		if _, e = c.Create(context.Background(), u, in); !errors.Is(e, ErrInvalidInput) {
			t.Fatalf("accepted %+v: %v", in, e)
		}
	}
}

func TestOverBudgetItemsAndFundingAreAdvisory(t *testing.T) {
	c, f, u := commandFixture()
	p, e := c.Create(context.Background(), u, Input{Name: "PC", CurrencyCode: "USD", Budget: "100"})
	if e != nil {
		t.Fatal(e)
	}
	if e = c.SaveItem(
		context.Background(),
		u,
		p,
		uuid.Nil,
		"GPU",
		"150",
	); e != nil ||
		f.item.PriceCents != 15000 {
		t.Fatalf("over budget item blocked: %v", e)
	}
	if e = c.Link(context.Background(), u, p, uuid.New(), Purchase); e != nil {
		t.Fatalf("purchase blocked: %v", e)
	}
	if e = c.SaveItem(
		context.Background(),
		uuid.New(),
		p,
		uuid.Nil,
		"Other",
		"1",
	); !errors.Is(
		e,
		ErrNotFound,
	) {
		t.Fatalf("foreign item accepted: %v", e)
	}
	if e = c.SaveItem(
		context.Background(),
		u,
		p,
		uuid.Nil,
		"GPU",
		"-1",
	); !errors.Is(
		e,
		ErrInvalidItem,
	) {
		t.Fatalf("negative item: %v", e)
	}
	if e = c.Link(
		context.Background(),
		u,
		p,
		uuid.New(),
		Role("other"),
	); !errors.Is(
		e,
		ErrInvalidTransaction,
	) {
		t.Fatalf("unknown role: %v", e)
	}
}

func TestProjectPositionAndGuidance(t *testing.T) {
	v := View{
		Project:        Project{BudgetCents: 10000, MarginBelowCents: 1000, MarginAboveCents: 2000},
		ItemCount:      1,
		PlannedCents:   12000,
		FundedCents:    8000,
		SpentCents:     3000,
		WithdrawnCents: 1000,
	}
	if v.BalanceCents() != 4000 || v.StillNeededCents() != 3000 || len(v.Guidance()) != 0 {
		t.Fatalf("position: %+v %v", v, v.Guidance())
	}
	v.PlannedCents = 12001
	if len(v.Guidance()) != 1 {
		t.Fatal("missing upper margin warning")
	}
	v.PlannedCents = 8999
	if len(v.Guidance()) != 1 {
		t.Fatal("missing lower margin guidance")
	}
	v.ItemCount = 0
	v.SpentCents = 13000
	if len(v.Guidance()) != 2 {
		t.Fatal("missing overspending and funding warnings")
	}
	v = View{Project: Project{BudgetCents: math.MaxInt64, MarginAboveCents: 0}}
	if v.UpperCents() != math.MaxInt64 {
		t.Fatal("maximum budget overflow")
	}
}

func TestUnrepresentableProjectTotalsDoNotWrap(t *testing.T) {
	v := View{Project: Project{BudgetCents: math.MaxInt64}, WithdrawnCents: 1}
	if validateTotals(v) == nil {
		t.Fatal("funding requirement would overflow")
	}
	v.BudgetCents = 1
	v.SpentCents = math.MaxInt64
	if validateTotals(v) == nil {
		t.Fatal("remaining balance would overflow")
	}
}
