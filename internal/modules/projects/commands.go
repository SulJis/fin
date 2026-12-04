package projects

import (
	"context"
	"math"
	"strings"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/currencies"
	"github.com/suljis/fin/internal/money"
)

type CurrencyQueries interface {
	Get(context.Context, string) (currencies.Currency, error)
}
type Commands struct {
	repo       WriteRepository
	currencies CurrencyQueries
	ids        id.Generator
	clock      clock.Source
}

func NewCommands(
	repo WriteRepository,
	currencies CurrencyQueries,
	ids id.Generator,
	clock clock.Source,
) *Commands {
	return &Commands{repo, currencies, ids, clock}
}

func (c *Commands) build(input Input) (Project, error) {
	p := Project{
		Name:         strings.TrimSpace(input.Name),
		CurrencyCode: strings.ToUpper(strings.TrimSpace(input.CurrencyCode)),
	}
	budget, err := money.Parse(input.Budget, p.CurrencyCode)
	if err != nil || !unsignedDecimal(input.Budget) || p.Name == "" || len(p.Name) > 200 {
		return p, ErrInvalidInput
	}
	p.BudgetCents = budget.Cents()
	if input.MarginBelow == "" {
		input.MarginBelow = "0"
	}
	if input.MarginAbove == "" {
		input.MarginAbove = "0"
	}
	p.MarginBelowCents, err = money.ParseSignedCents(input.MarginBelow)
	if err != nil || !unsignedDecimal(input.MarginBelow) || p.MarginBelowCents < 0 ||
		p.MarginBelowCents > p.BudgetCents {
		return p, ErrInvalidInput
	}
	p.MarginAboveCents, err = money.ParseSignedCents(input.MarginAbove)
	if err != nil || !unsignedDecimal(input.MarginAbove) || p.MarginAboveCents < 0 ||
		p.MarginAboveCents > math.MaxInt64-p.BudgetCents {
		return p, ErrInvalidInput
	}
	return p, nil
}

func (c *Commands) Create(ctx context.Context, user uuid.UUID, input Input) (uuid.UUID, error) {
	p, err := c.build(input)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err = c.currencies.Get(ctx, p.CurrencyCode); err != nil {
		return uuid.Nil, ErrInvalidInput
	}
	p.ID, p.UserID = c.ids.New(), user
	p.CreatedAt = c.clock.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	return p.ID, c.repo.Create(ctx, p)
}

func (c *Commands) Update(ctx context.Context, user, id uuid.UUID, input Input) error {
	current, err := c.repo.Get(ctx, user, id)
	if err != nil {
		return err
	}
	input.CurrencyCode = current.CurrencyCode
	p, err := c.build(input)
	if err != nil {
		return err
	}
	p.ID, p.UserID, p.CreatedAt, p.UpdatedAt = id, user, current.CreatedAt, c.clock.Now().UTC()
	return c.repo.Update(ctx, p)
}

func (c *Commands) Delete(ctx context.Context, user, id uuid.UUID) error {
	return c.repo.Delete(ctx, user, id)
}

func (c *Commands) SaveItem(
	ctx context.Context,
	user, project, item uuid.UUID,
	name, price string,
) error {
	if _, err := c.repo.Get(ctx, user, project); err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	amount, err := money.ParseSignedCents(price)
	if err != nil || !unsignedDecimal(price) || amount < 0 || name == "" || len(name) > 200 {
		return ErrInvalidItem
	}
	create := item == uuid.Nil
	if create {
		item = c.ids.New()
	}
	return c.repo.SaveItem(
		ctx,
		Item{
			ID:         item,
			UserID:     user,
			ProjectID:  project,
			Name:       name,
			PriceCents: amount,
			CreatedAt:  c.clock.Now().UTC(),
		},
		create,
	)
}

func (c *Commands) DeleteItem(ctx context.Context, user, project, item uuid.UUID) error {
	return c.repo.DeleteItem(ctx, user, project, item)
}

func (c *Commands) Link(
	ctx context.Context,
	user, project, transaction uuid.UUID,
	role Role,
) error {
	if role != Contribution && role != Purchase && role != Withdrawal {
		return ErrInvalidTransaction
	}
	return c.repo.Link(
		ctx,
		Link{
			UserID:        user,
			ProjectID:     project,
			TransactionID: transaction,
			Role:          role,
			LinkedAt:      c.clock.Now().UTC(),
		},
	)
}

func (c *Commands) Unlink(ctx context.Context, user, project, transaction uuid.UUID) error {
	return c.repo.Unlink(ctx, user, project, transaction)
}

func unsignedDecimal(value string) bool {
	for _, char := range strings.TrimSpace(value) {
		if (char < '0' || char > '9') && char != '.' {
			return false
		}
	}
	return true
}
