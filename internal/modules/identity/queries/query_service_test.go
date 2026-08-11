package queries_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/modules/identity/queries"
)

type repositoryFake struct{ principal identity.Principal }

func (*repositoryFake) GetUser(context.Context, uuid.UUID) (*identity.User, error) {
	return nil, nil
}

func (*repositoryFake) GetUserByEmail(context.Context, string) (*identity.User, error) {
	return nil, nil
}
func (*repositoryFake) AddUser(context.Context, identity.User) error       { return nil }
func (*repositoryFake) SaveUser(context.Context, identity.User) error      { return nil }
func (*repositoryFake) AddSession(context.Context, identity.Session) error { return nil }
func (r *repositoryFake) GetPrincipalBySessionHash(context.Context, []byte, time.Time) (identity.Principal, error) {
	return r.principal, nil
}
func (*repositoryFake) RevokeSession(context.Context, []byte, time.Time) error     { return nil }
func (*repositoryFake) RevokeSessions(context.Context, uuid.UUID, time.Time) error { return nil }

func TestAuthenticateDelegatesWithTokenHash(t *testing.T) {
	want := identity.Principal{UserID: uuid.New(), Email: "user@example.com"}
	service := queries.NewService(&repositoryFake{principal: want}, clock.SourceFunc(clock.Now))
	got, err := service.Authenticate(context.Background(), "token")
	if err != nil || got != want {
		t.Fatalf("unexpected principal: %+v, %v", got, err)
	}
}
