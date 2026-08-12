package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/suljis/fin/internal/modules/identity"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
)

type Repository struct{ db DBTX }

func NewRepository(db DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) queries(ctx context.Context) *Queries {
	return New(transactionpostgres.Resolve(ctx, r.db))
}

func (r *Repository) GetUser(ctx context.Context, userID uuid.UUID) (*identity.User, error) {
	row, err := r.queries(ctx).GetUser(ctx, uuidToPG(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &identity.User{
		ID: uuidFromPG(row.ID), Email: row.Email, PasswordHash: row.PasswordHash,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*identity.User, error) {
	row, err := r.queries(ctx).GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &identity.User{
		ID: uuidFromPG(row.ID), Email: row.Email, PasswordHash: row.PasswordHash,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *Repository) AddUser(ctx context.Context, user identity.User) error {
	err := r.queries(ctx).AddUser(ctx, AddUserParams{
		ID: uuidToPG(user.ID), Email: user.Email, PasswordHash: user.PasswordHash,
	})
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return identity.ErrEmailExists
	}
	return err
}

func (r *Repository) SaveUser(ctx context.Context, user identity.User) error {
	return r.queries(ctx).SaveUser(ctx, SaveUserParams{
		ID: uuidToPG(user.ID), PasswordHash: user.PasswordHash, UpdatedAt: timeToPG(user.UpdatedAt),
	})
}

func (r *Repository) AddSession(ctx context.Context, session identity.Session) error {
	return r.queries(ctx).AddSession(ctx, AddSessionParams{
		ID: uuidToPG(session.ID), UserID: uuidToPG(session.UserID), TokenHash: session.TokenHash,
		ExpiresAt: timeToPG(session.ExpiresAt),
		UserAgent: session.UserAgent,
		IpAddress: session.IPAddress,
	})
}

func (r *Repository) GetPrincipalBySessionHash(
	ctx context.Context,
	hash []byte,
	now time.Time,
) (identity.Principal, error) {
	row, err := r.queries(ctx).GetPrincipalBySessionHash(ctx, GetPrincipalBySessionHashParams{
		TokenHash: hash, ExpiresAt: timeToPG(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.Principal{}, identity.ErrUnauthenticated
	}
	if err != nil {
		return identity.Principal{}, err
	}
	return identity.Principal{UserID: uuidFromPG(row.UserID), Email: row.Email}, nil
}

func (r *Repository) RevokeSession(ctx context.Context, hash []byte, now time.Time) error {
	return r.queries(ctx).RevokeSession(ctx, RevokeSessionParams{
		TokenHash: hash, RevokedAt: timeToPG(now),
	})
}

func (r *Repository) RevokeSessions(ctx context.Context, userID uuid.UUID, now time.Time) error {
	return r.queries(ctx).RevokeSessions(ctx, RevokeSessionsParams{
		UserID: uuidToPG(userID), RevokedAt: timeToPG(now),
	})
}

var (
	_ identity.WriteRepository = (*Repository)(nil)
	_ identity.ReadRepository  = (*Repository)(nil)
)

func uuidToPG(value uuid.UUID) pgtype.UUID   { return pgtype.UUID{Bytes: value, Valid: true} }
func uuidFromPG(value pgtype.UUID) uuid.UUID { return uuid.UUID(value.Bytes) }
func timeToPG(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}
