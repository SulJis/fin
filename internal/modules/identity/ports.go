package identity

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/transaction"
)

type Principal struct {
	UserID uuid.UUID
	Email  string
}

type Repository interface {
	GetUser(context.Context, uuid.UUID) (*User, error)
	GetUserByEmail(context.Context, string) (*User, error)
	AddUser(context.Context, User) error
	SaveUser(context.Context, User) error
	AddSession(context.Context, Session) error
	GetPrincipalBySessionHash(context.Context, []byte, time.Time) (Principal, error)
	RevokeSession(context.Context, []byte, time.Time) error
	RevokeSessions(context.Context, uuid.UUID, time.Time) error
}

type PasswordHasher interface {
	Hash(context.Context, string) (string, error)
	Compare(context.Context, string, string) error
}

type TokenGenerator interface {
	Generate() (token string, hash []byte, err error)
}

type TxManager = transaction.Manager
