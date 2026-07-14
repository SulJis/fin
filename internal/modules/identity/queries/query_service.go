package queries

import (
	"context"
	"strings"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/modules/identity"
)

type principalContextKey struct{}

type Principal = identity.Principal

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok
}

type Service struct {
	repository identity.Repository
	clock      clock.Source
}

func NewService(repository identity.Repository, clock clock.Source) *Service {
	return &Service{repository: repository, clock: clock}
}

func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	if strings.TrimSpace(token) == "" {
		return Principal{}, identity.ErrUnauthenticated
	}
	return s.repository.GetPrincipalBySessionHash(ctx, identity.HashToken(token), s.clock.Now().UTC())
}
