package identity

import (
	"context"
	"strings"

	"github.com/suljis/fin/internal/clock"
)

type principalContextKey struct{}

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok
}

type Queries struct {
	repository ReadRepository
	clock      clock.Source
}

func NewQueries(repository ReadRepository, clock clock.Source) *Queries {
	return &Queries{repository: repository, clock: clock}
}

func (s *Queries) Authenticate(ctx context.Context, token string) (Principal, error) {
	if strings.TrimSpace(token) == "" {
		return Principal{}, ErrUnauthenticated
	}
	return s.repository.GetPrincipalBySessionHash(ctx, HashToken(token), s.clock.Now().UTC())
}
