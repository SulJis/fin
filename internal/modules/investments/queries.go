package investments

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/pagination"
)

type Queries struct {
	repository ReadRepository
	clock      clock.Source
}

func NewQueries(repository ReadRepository, clock clock.Source) *Queries {
	return &Queries{repository: repository, clock: clock}
}

func (q *Queries) List(ctx context.Context, userID uuid.UUID, page pagination.Page) (pagination.Result[PositionView], error) {
	now := q.clock.Now().UTC()
	result, err := q.repository.List(ctx, userID, now, page)
	if err != nil {
		return result, err
	}
	for index := range result.Items {
		enrich(&result.Items[index], now)
	}
	return result, nil
}

func (q *Queries) Get(ctx context.Context, userID, id uuid.UUID) (PositionView, error) {
	result, err := q.repository.GetView(ctx, userID, id)
	if err == nil {
		enrich(&result, q.clock.Now().UTC())
	}
	return result, err
}

func (q *Queries) Upcoming(ctx context.Context, userID uuid.UUID, limit int) ([]PaymentView, error) {
	now := q.clock.Now().UTC()
	return q.repository.Upcoming(ctx, userID, now, limit)
}

func (q *Queries) Summary(ctx context.Context, userID uuid.UUID) ([]CurrencySummary, error) {
	return q.repository.Currencies(ctx, userID, q.clock.Now().UTC())
}

func enrich(view *PositionView, asOf time.Time) {
	if view.Status == Closed {
		view.CurrentValueCents = 0
		return
	}
	if view.Type == ETF {
		if view.Quote == nil {
			view.Unpriced = true
			return
		}
		view.CurrentValueCents, _ = ETFValue(view.Quantity, view.Quote.PriceCents)
		view.Stale = view.Quote.ValuedOn.Before(asOf.AddDate(0, 0, -7))
		return
	}
	base := view.PrincipalCents
	if view.Type == OVDP {
		quantity, _, _ := ParseDecimal(view.Quantity)
		base, _ = multiplyCents(view.FaceValueCents, quantity)
	}
	base += view.CapitalizedCents
	view.CurrentValueCents = base
	lastAccrual := view.OpenedOn
	if view.AccrualFrom != nil && view.AccrualFrom.After(lastAccrual) {
		lastAccrual = *view.AccrualFrom
	}
	for index := range view.Payments {
		payment := &view.Payments[index]
		if payment.Kind == Redemption {
			if payment.ReceivedAt == nil && view.NextPayment == nil {
				copy := *payment
				view.NextPayment = &copy
			}
			continue
		}
		if payment.Kind == Capitalization {
			if !payment.DueOn.After(asOf) {
				base += payment.ExpectedCents
				view.CurrentValueCents += payment.ExpectedCents
				if payment.DueOn.After(lastAccrual) {
					lastAccrual = payment.DueOn
				}
			} else if view.NextPayment == nil {
				copy := *payment
				view.NextPayment = &copy
			}
			continue
		}
		if payment.ReceivedAt != nil {
			if payment.DueOn.After(lastAccrual) {
				lastAccrual = payment.DueOn
			}
			continue
		}
		if view.NextPayment == nil {
			copy := *payment
			view.NextPayment = &copy
		}
	}
	accrualTo := asOf
	if view.MaturityOn != nil && accrualTo.After(*view.MaturityOn) {
		accrualTo = *view.MaturityOn
	}
	view.AccruedCents, _ = AccruedInterest(base, view.AnnualRate, lastAccrual, accrualTo)
	view.CurrentValueCents += view.AccruedCents
}
