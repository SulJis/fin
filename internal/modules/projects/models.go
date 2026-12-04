package projects

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput = errors.New(
		"enter a name, positive budget, and non-negative margins; lower margin must not exceed budget",
	)
	ErrInvalidItem = errors.New(
		"enter an item name and a non-negative price with at most two decimal places",
	)
	ErrNotFound           = errors.New("project or item not found")
	ErrInvalidTransaction = errors.New(
		"choose an available transaction in the project's currency and a valid role",
	)
	ErrConflict = errors.New("this transaction is already linked to a project")
)

type Project struct {
	ID, UserID                                      uuid.UUID
	Name, CurrencyCode                              string
	BudgetCents, MarginBelowCents, MarginAboveCents int64
	CreatedAt, UpdatedAt                            time.Time
}
type (
	Input struct{ Name, CurrencyCode, Budget, MarginBelow, MarginAbove string }
	Item  struct {
		ID, UserID, ProjectID uuid.UUID
		Name                  string
		PriceCents            int64
		CreatedAt             time.Time
	}
)
type Role string

const (
	Contribution Role = "contribution"
	Purchase     Role = "purchase"
	Withdrawal   Role = "withdrawal"
)

type Link struct {
	UserID, ProjectID, TransactionID uuid.UUID
	Role                             Role
	LinkedAt                         time.Time
}
type Activity struct {
	TransactionID                          uuid.UUID
	Role                                   Role
	AccountName, Description, CurrencyCode string
	AmountCents                            int64
	OccurredAt                             time.Time
}
type View struct {
	Project
	PlannedCents, FundedCents, SpentCents, WithdrawnCents int64
	ItemCount                                             int
	ExcludedCount                                         int
}

func (v View) LowerCents() int64   { return v.BudgetCents - v.MarginBelowCents }
func (v View) UpperCents() int64   { return v.BudgetCents + v.MarginAboveCents }
func (v View) BalanceCents() int64 { return v.FundedCents - v.WithdrawnCents - v.SpentCents }

func (v View) StillNeededCents() int64 {
	return max(0, v.BudgetCents-(v.FundedCents-v.WithdrawnCents))
}

func (v View) Guidance() []string {
	var messages []string
	if v.ExcludedCount > 0 {
		messages = append(
			messages,
			"Some linked transactions now use another currency. "+
				"They remain listed but are excluded from project totals; review or unlink them.",
		)
	}
	if v.ItemCount > 0 && v.PlannedCents > v.UpperCents() {
		messages = append(
			messages,
			"Planned items exceed your upper budget margin. You can keep this plan or adjust it.",
		)
	} else if v.ItemCount > 0 && v.PlannedCents < v.LowerCents() {
		messages = append(
			messages,
			"Planned items are below your budget range. "+
				"You may still have items to add, or need less than expected.",
		)
	}
	if v.SpentCents > v.UpperCents() {
		messages = append(
			messages,
			"Spending exceeds your upper budget margin. Your transactions have still been recorded.",
		)
	}
	if v.BalanceCents() < 0 {
		messages = append(
			messages,
			"Spending and withdrawals exceed linked funding. "+
				"Link any missing contributions to complete the picture.",
		)
	}
	return messages
}
