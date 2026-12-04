package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/suljis/fin/internal/modules/projects"
	"github.com/suljis/fin/internal/pagination"
	tx "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func NewRepository(db DBTX) *Repository                    { return &Repository{db} }
func (r *Repository) queries(ctx context.Context) *Queries { return New(tx.Resolve(ctx, r.db)) }

func uid(
	id uuid.UUID,
) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func stamp(
	t time.Time,
) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func mapped(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return projects.ErrNotFound
	}
	var e *pgconn.PgError
	if errors.As(err, &e) {
		if e.Code == "23505" {
			return projects.ErrConflict
		}
		if e.Code == "23503" {
			return projects.ErrNotFound
		}
	}
	return err
}

func affected(n int64, err error) error {
	if err != nil {
		return mapped(err)
	}
	if n == 0 {
		return projects.ErrNotFound
	}
	return nil
}

func (r *Repository) Create(ctx context.Context, p projects.Project) error {
	return mapped(
		r.queries(ctx).
			CreateProject(ctx, CreateProjectParams{
				ID:               uid(p.ID),
				UserID:           uid(p.UserID),
				Name:             p.Name,
				CurrencyCode:     p.CurrencyCode,
				BudgetCents:      p.BudgetCents,
				MarginBelowCents: p.MarginBelowCents,
				MarginAboveCents: p.MarginAboveCents,
				CreatedAt:        stamp(p.CreatedAt),
			}),
	)
}

func (r *Repository) Get(ctx context.Context, user, id uuid.UUID) (projects.Project, error) {
	p, e := r.queries(ctx).GetProject(ctx, GetProjectParams{UserID: uid(user), ID: uid(id)})
	return project(p), mapped(e)
}

func project(p Project) projects.Project {
	return projects.Project{
		ID:               uuid.UUID(p.ID.Bytes),
		UserID:           uuid.UUID(p.UserID.Bytes),
		Name:             p.Name,
		CurrencyCode:     p.CurrencyCode,
		BudgetCents:      p.BudgetCents,
		MarginBelowCents: p.MarginBelowCents,
		MarginAboveCents: p.MarginAboveCents,
		CreatedAt:        p.CreatedAt.Time,
		UpdatedAt:        p.UpdatedAt.Time,
	}
}

func view(p ProjectSummary) projects.View {
	return projects.View{
		Project: project(
			Project{
				ID:               p.ID,
				UserID:           p.UserID,
				Name:             p.Name,
				CurrencyCode:     p.CurrencyCode,
				BudgetCents:      p.BudgetCents,
				MarginBelowCents: p.MarginBelowCents,
				MarginAboveCents: p.MarginAboveCents,
				CreatedAt:        p.CreatedAt,
				UpdatedAt:        p.UpdatedAt,
			},
		),
		PlannedCents:   p.PlannedCents,
		ItemCount:      int(p.ItemCount),
		ExcludedCount:  int(p.ExcludedCount),
		FundedCents:    p.FundedCents,
		SpentCents:     p.SpentCents,
		WithdrawnCents: p.WithdrawnCents,
	}
}

func (r *Repository) Update(ctx context.Context, p projects.Project) error {
	return affected(
		r.queries(ctx).
			UpdateProject(ctx, UpdateProjectParams{
				UserID:           uid(p.UserID),
				ID:               uid(p.ID),
				Name:             p.Name,
				BudgetCents:      p.BudgetCents,
				MarginBelowCents: p.MarginBelowCents,
				MarginAboveCents: p.MarginAboveCents,
				UpdatedAt:        stamp(p.UpdatedAt),
			}),
	)
}

func (r *Repository) Delete(ctx context.Context, user, id uuid.UUID) error {
	return affected(
		r.queries(ctx).DeleteProject(ctx, DeleteProjectParams{UserID: uid(user), ID: uid(id)}),
	)
}

func (r *Repository) SaveItem(ctx context.Context, i projects.Item, create bool) error {
	if create {
		return mapped(
			r.queries(ctx).
				CreateItem(ctx, CreateItemParams{
					ID:         uid(i.ID),
					UserID:     uid(i.UserID),
					ProjectID:  uid(i.ProjectID),
					Name:       i.Name,
					PriceCents: i.PriceCents,
					CreatedAt:  stamp(i.CreatedAt),
				}),
		)
	}
	return affected(
		r.queries(ctx).
			UpdateItem(ctx, UpdateItemParams{
				UserID:     uid(i.UserID),
				ProjectID:  uid(i.ProjectID),
				ID:         uid(i.ID),
				Name:       i.Name,
				PriceCents: i.PriceCents,
			}),
	)
}

func (r *Repository) DeleteItem(ctx context.Context, user, project, id uuid.UUID) error {
	return affected(
		r.queries(ctx).
			DeleteItem(ctx, DeleteItemParams{UserID: uid(user), ProjectID: uid(project), ID: uid(id)}),
	)
}

func (r *Repository) Link(ctx context.Context, l projects.Link) error {
	n, e := r.queries(ctx).
		LinkTransaction(ctx, LinkTransactionParams{
			UserID:        uid(l.UserID),
			ProjectID:     uid(l.ProjectID),
			TransactionID: uid(l.TransactionID),
			Role:          string(l.Role),
			LinkedAt:      stamp(l.LinkedAt),
		})
	if e == nil && n == 0 {
		return projects.ErrInvalidTransaction
	}
	return mapped(e)
}

func (r *Repository) Unlink(ctx context.Context, user, project, id uuid.UUID) error {
	return affected(
		r.queries(ctx).
			UnlinkTransaction(ctx, UnlinkTransactionParams{
				UserID: uid(user), ProjectID: uid(project), TransactionID: uid(id),
			}),
	)
}

func (r *Repository) GetView(ctx context.Context, user, id uuid.UUID) (projects.View, error) {
	p, e := r.queries(ctx).GetProjectView(ctx, GetProjectViewParams{UserID: uid(user), ID: uid(id)})
	return view(p), mapped(e)
}

func (r *Repository) List(
	ctx context.Context,
	user uuid.UUID,
	p pagination.Page,
) (pagination.Result[projects.View], error) {
	result := pagination.Result[projects.View]{Page: p}
	q := r.queries(ctx)
	rows, e := q.ListProjects(
		ctx,
		ListProjectsParams{
			UserID:     uid(user),
			PageSize:   int32(p.Size),
			PageOffset: int32(p.Offset()),
		},
	)
	if e != nil {
		return result, e
	}
	for _, row := range rows {
		result.Items = append(result.Items, view(row))
	}
	count, e := q.CountProjects(ctx, uid(user))
	result.Total = int(count)
	return result, e
}

func (r *Repository) Items(
	ctx context.Context,
	user, id uuid.UUID,
	p pagination.Page,
) (pagination.Result[projects.Item], error) {
	result := pagination.Result[projects.Item]{Page: p}
	q := r.queries(ctx)
	rows, e := q.ListItems(
		ctx,
		ListItemsParams{
			UserID:     uid(user),
			ProjectID:  uid(id),
			PageSize:   int32(p.Size),
			PageOffset: int32(p.Offset()),
		},
	)
	if e != nil {
		return result, e
	}
	for _, i := range rows {
		result.Items = append(
			result.Items,
			projects.Item{
				ID:         uuid.UUID(i.ID.Bytes),
				UserID:     uuid.UUID(i.UserID.Bytes),
				ProjectID:  uuid.UUID(i.ProjectID.Bytes),
				Name:       i.Name,
				PriceCents: i.PriceCents,
				CreatedAt:  i.CreatedAt.Time,
			},
		)
	}
	count, e := q.CountItems(ctx, CountItemsParams{UserID: uid(user), ProjectID: uid(id)})
	result.Total = int(count)
	return result, e
}

func (r *Repository) Activity(
	ctx context.Context,
	user, id uuid.UUID,
	p pagination.Page,
) (pagination.Result[projects.Activity], error) {
	result := pagination.Result[projects.Activity]{Page: p}
	q := r.queries(ctx)
	rows, e := q.ListProjectActivity(
		ctx,
		ListProjectActivityParams{
			UserID:     uid(user),
			ProjectID:  uid(id),
			PageSize:   int32(p.Size),
			PageOffset: int32(p.Offset()),
		},
	)
	if e != nil {
		return result, e
	}
	for _, i := range rows {
		result.Items = append(
			result.Items,
			projects.Activity{
				TransactionID: uuid.UUID(i.TransactionID.Bytes),
				Role:          projects.Role(i.Role),
				AccountName:   i.AccountName,
				CurrencyCode:  i.CurrencyCode,
				Description:   i.Description,
				AmountCents:   i.AmountCents,
				OccurredAt:    i.OccurredAt.Time,
			},
		)
	}
	count, e := q.CountProjectActivity(
		ctx,
		CountProjectActivityParams{UserID: uid(user), ProjectID: uid(id)},
	)
	result.Total = int(count)
	return result, e
}

func (r *Repository) Candidates(
	ctx context.Context,
	user, id uuid.UUID,
	p pagination.Page,
) (pagination.Result[projects.Activity], error) {
	result := pagination.Result[projects.Activity]{Page: p}
	q := r.queries(ctx)
	rows, e := q.ListCandidates(
		ctx,
		ListCandidatesParams{
			UserID:     uid(user),
			ProjectID:  uid(id),
			PageSize:   int32(p.Size),
			PageOffset: int32(p.Offset()),
		},
	)
	if e != nil {
		return result, e
	}
	for _, i := range rows {
		result.Items = append(
			result.Items,
			projects.Activity{
				TransactionID: uuid.UUID(i.TransactionID.Bytes),
				Role:          projects.Role(i.Role),
				AccountName:   i.AccountName,
				CurrencyCode:  i.CurrencyCode,
				Description:   i.Description,
				AmountCents:   i.AmountCents,
				OccurredAt:    i.OccurredAt.Time,
			},
		)
	}
	count, e := q.CountCandidates(ctx, CountCandidatesParams{UserID: uid(user), ProjectID: uid(id)})
	result.Total = int(count)
	return result, e
}

var (
	_ projects.WriteRepository = (*Repository)(nil)
	_ projects.ReadRepository  = (*Repository)(nil)
)
