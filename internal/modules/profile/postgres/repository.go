package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/suljis/fin/internal/modules/profile"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) queries(ctx context.Context) *Queries {
	return New(transactionpostgres.Resolve(ctx, r.db))
}

func (r *Repository) Get(ctx context.Context, userID uuid.UUID) (profile.View, error) {
	row, err := r.queries(ctx).GetProfile(ctx, uuidToPG(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return profile.View{}, profile.ErrNotFound
	}
	if err != nil {
		return profile.View{}, err
	}
	return viewFromGet(row), nil
}

func (r *Repository) Save(
	ctx context.Context,
	userID uuid.UUID,
	update profile.Update,
) (profile.View, error) {
	row, err := r.queries(ctx).SaveProfile(ctx, SaveProfileParams{
		UserID: uuidToPG(userID), FirstName: update.FirstName, LastName: update.LastName,
		DisplayName: update.DisplayName, AvatarUrl: update.AvatarURL,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return profile.View{}, profile.ErrNotFound
	}
	if err != nil {
		return profile.View{}, err
	}
	return viewFromSave(row), nil
}

func viewFromGet(row GetProfileRow) profile.View {
	return profile.View{
		UserID: uuidFromPG(row.UserID), Email: row.Email,
		FirstName: text(row.FirstName), LastName: text(row.LastName),
		DisplayName: text(row.DisplayName), AvatarURL: text(row.AvatarUrl),
		CreatedAt: timestamp(row.CreatedAt), UpdatedAt: timestamp(row.UpdatedAt),
	}
}

func viewFromSave(row SaveProfileRow) profile.View {
	created, updated := row.CreatedAt.Time, row.UpdatedAt.Time
	return profile.View{
		UserID: uuidFromPG(row.UserID), Email: row.Email,
		FirstName: text(row.FirstName), LastName: text(row.LastName),
		DisplayName: text(row.DisplayName), AvatarURL: text(row.AvatarUrl),
		CreatedAt: &created, UpdatedAt: &updated,
	}
}

func text(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func timestamp(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	result := value.Time
	return &result
}

var (
	_ profile.WriteRepository = (*Repository)(nil)
	_ profile.ReadRepository  = (*Repository)(nil)
)

func uuidToPG(value uuid.UUID) pgtype.UUID   { return pgtype.UUID{Bytes: value, Valid: true} }
func uuidFromPG(value pgtype.UUID) uuid.UUID { return uuid.UUID(value.Bytes) }
