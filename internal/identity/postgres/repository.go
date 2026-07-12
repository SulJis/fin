package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/suljis/fin/internal/identity"
)

type Repository struct{ queries *Queries }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{queries: New(pool)} }

func newRepository(db DBTX) *Repository { return &Repository{queries: New(db)} }

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*identity.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &identity.User{
		ID: uuidFromPG(row.ID), Email: row.Email, PasswordHash: row.PasswordHash,
	}, nil
}

func (r *Repository) AddUser(ctx context.Context, user identity.User) error {
	err := r.queries.AddUser(ctx, AddUserParams{
		ID: uuidToPG(user.ID), Email: user.Email, PasswordHash: user.PasswordHash,
	})
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return identity.ErrEmailExists
	}
	return err
}

func (r *Repository) AddSession(ctx context.Context, session identity.Session) error {
	return r.queries.AddSession(ctx, AddSessionParams{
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
	row, err := r.queries.GetPrincipalBySessionHash(ctx, GetPrincipalBySessionHashParams{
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
	return r.queries.RevokeSession(ctx, RevokeSessionParams{
		TokenHash: hash, RevokedAt: timeToPG(now),
	})
}

type TxManager struct{ pool *pgxpool.Pool }

func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

func (m *TxManager) WithinTransaction(
	ctx context.Context,
	fn func(identity.Repository) error,
) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = fn(newRepository(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var (
	_ identity.Repository = (*Repository)(nil)
	_ identity.TxManager  = (*TxManager)(nil)
)

func uuidToPG(value uuid.UUID) pgtype.UUID   { return pgtype.UUID{Bytes: value, Valid: true} }
func uuidFromPG(value pgtype.UUID) uuid.UUID { return uuid.UUID(value.Bytes) }
func timeToPG(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}
