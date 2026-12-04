package projects

import (
	"context"
	"errors"
	"math"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type Queries struct{ repo ReadRepository }

func NewQueries(repo ReadRepository) *Queries { return &Queries{repo} }

func (q *Queries) List(
	ctx context.Context,
	user uuid.UUID,
	p pagination.Page,
) (pagination.Result[View], error) {
	result, err := q.repo.List(ctx, user, p)
	if err != nil {
		return result, err
	}
	for _, view := range result.Items {
		if err = validateTotals(view); err != nil {
			return pagination.Result[View]{}, err
		}
	}
	return result, nil
}

func (q *Queries) Get(ctx context.Context, user, id uuid.UUID) (View, error) {
	view, err := q.repo.GetView(ctx, user, id)
	if err != nil {
		return view, err
	}
	return view, validateTotals(view)
}

// Refuse unrepresentable totals rather than wrap financial amounts into a false balance.
func validateTotals(v View) error {
	net := v.FundedCents - v.WithdrawnCents
	if net < 0 && (v.SpentCents > math.MaxInt64+net || v.BudgetCents > math.MaxInt64+net) {
		return errors.New("project totals exceed the supported monetary range")
	}
	return nil
}

func (q *Queries) Items(
	ctx context.Context,
	user, id uuid.UUID,
	p pagination.Page,
) (pagination.Result[Item], error) {
	return q.repo.Items(ctx, user, id, p)
}

func (q *Queries) Activity(
	ctx context.Context,
	user, id uuid.UUID,
	p pagination.Page,
) (pagination.Result[Activity], error) {
	return q.repo.Activity(ctx, user, id, p)
}

func (q *Queries) Candidates(
	ctx context.Context,
	user, id uuid.UUID,
	p pagination.Page,
) (pagination.Result[Activity], error) {
	return q.repo.Candidates(ctx, user, id, p)
}
