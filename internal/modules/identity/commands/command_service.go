package commands

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/identity"
	"github.com/suljis/fin/internal/transaction"
)

type Service struct {
	repository identity.Repository
	txManager  transaction.Manager
	passwords  identity.PasswordHasher
	tokens     identity.TokenGenerator
	sessionTTL time.Duration
	now        func() time.Time
	newID      func() uuid.UUID
}

func NewService(
	repository identity.Repository,
	txManager transaction.Manager,
	passwords identity.PasswordHasher,
	tokens identity.TokenGenerator,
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
		return "", identity.ErrInvalidPassword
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
	err = s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		existing, getErr := s.repository.GetUserByEmail(txCtx, email)
		if getErr != nil {
			return getErr
		}
		if existing != nil {
			return identity.ErrEmailExists
		}
		userID := s.newID()
		if addErr := s.repository.AddUser(txCtx, identity.User{
			ID: userID, Email: email, PasswordHash: passwordHash,
		}); addErr != nil {
			return addErr
		}
		return s.repository.AddSession(txCtx, identity.Session{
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
		return "", identity.ErrInvalidCredentials
	}
	user, err := s.repository.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if user == nil || s.passwords.Compare(ctx, user.PasswordHash, password) != nil {
		return "", identity.ErrInvalidCredentials
	}
	token, tokenHash, err := s.tokens.Generate()
	if err != nil {
		return "", err
	}
	now := s.now().UTC()
	if err = s.repository.AddSession(ctx, identity.Session{
		ID: s.newID(), UserID: user.ID, TokenHash: tokenHash,
		ExpiresAt: now.Add(s.sessionTTL), UserAgent: userAgent, IPAddress: ipAddress,
	}); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	return s.repository.RevokeSession(ctx, identity.HashToken(token), s.now().UTC())
}

func normalizeEmail(raw string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || len(normalized) > 254 {
		return "", identity.ErrInvalidEmail
	}
	return normalized, nil
}
