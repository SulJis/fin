package identity

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrEmailExists        = errors.New("email already exists")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("unauthenticated")
)

type Principal struct {
	UserID uuid.UUID
	Email  string
}

type principalContextKey struct{}

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok
}

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
}

type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash []byte
	ExpiresAt time.Time
	UserAgent string
	IPAddress string
}

type Repository interface {
	GetUserByEmail(context.Context, string) (*User, error)
	AddUser(context.Context, User) error
	AddSession(context.Context, Session) error
	GetPrincipalBySessionHash(context.Context, []byte, time.Time) (Principal, error)
	RevokeSession(context.Context, []byte, time.Time) error
}

type TxManager interface {
	WithinTransaction(context.Context, func(Repository) error) error
}

type PasswordHasher interface {
	Hash(context.Context, string) (string, error)
	Compare(context.Context, string, string) error
}

type TokenGenerator interface {
	Generate() (token string, hash []byte, err error)
}

type Service struct {
	repository Repository
	txManager  TxManager
	passwords  PasswordHasher
	tokens     TokenGenerator
	sessionTTL time.Duration
	now        func() time.Time
	newID      func() uuid.UUID
}

func NewService(
	repository Repository,
	txManager TxManager,
	passwords PasswordHasher,
	tokens TokenGenerator,
	sessionTTL time.Duration,
) *Service {
	return &Service{
		repository: repository, txManager: txManager, passwords: passwords, tokens: tokens,
		sessionTTL: sessionTTL, now: time.Now, newID: uuid.New,
	}
}

func (s *Service) Register(
	ctx context.Context,
	email, password, userAgent, ipAddress string,
) (string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return "", err
	}
	if len(password) < 12 || len(password) > 72 {
		return "", ErrInvalidPassword
	}
	passwordHash, err := s.passwords.Hash(ctx, password)
	if err != nil {
		return "", err
	}
	token, tokenHash, err := s.tokens.Generate()
	if err != nil {
		return "", err
	}
	now := s.now().UTC()
	err = s.txManager.WithinTransaction(ctx, func(repository Repository) error {
		existing, getErr := repository.GetUserByEmail(ctx, email)
		if getErr != nil {
			return getErr
		}
		if existing != nil {
			return ErrEmailExists
		}
		userID := s.newID()
		if addErr := repository.AddUser(ctx, User{
			ID: userID, Email: email, PasswordHash: passwordHash,
		}); addErr != nil {
			return addErr
		}
		return repository.AddSession(ctx, Session{
			ID: s.newID(), UserID: userID, TokenHash: tokenHash,
			ExpiresAt: now.Add(s.sessionTTL), UserAgent: userAgent, IPAddress: ipAddress,
		})
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Login(
	ctx context.Context,
	email, password, userAgent, ipAddress string,
) (string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	user, err := s.repository.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if user == nil || s.passwords.Compare(ctx, user.PasswordHash, password) != nil {
		return "", ErrInvalidCredentials
	}
	token, tokenHash, err := s.tokens.Generate()
	if err != nil {
		return "", err
	}
	now := s.now().UTC()
	if err = s.repository.AddSession(ctx, Session{
		ID: s.newID(), UserID: user.ID, TokenHash: tokenHash,
		ExpiresAt: now.Add(s.sessionTTL), UserAgent: userAgent, IPAddress: ipAddress,
	}); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	if strings.TrimSpace(token) == "" {
		return Principal{}, ErrUnauthenticated
	}
	hash := HashToken(token)
	principal, err := s.repository.GetPrincipalBySessionHash(ctx, hash, s.now().UTC())
	if err != nil {
		return Principal{}, err
	}
	return principal, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	return s.repository.RevokeSession(ctx, HashToken(token), s.now().UTC())
}

func normalizeEmail(raw string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || len(normalized) > 254 {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}
