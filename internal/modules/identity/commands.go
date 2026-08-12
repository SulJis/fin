package identity

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/transaction"
)

type Commands struct {
	repository WriteRepository
	txManager  transaction.Manager
	passwords  PasswordHasher
	tokens     TokenGenerator
	sessionTTL time.Duration
	clock      clock.Source
	ids        id.Generator
}

func NewCommands(
	repository WriteRepository,
	txManager transaction.Manager,
	passwords PasswordHasher,
	tokens TokenGenerator,
	sessionTTL time.Duration,
	ids id.Generator,
	clock clock.Source,
) *Commands {
	return &Commands{
		repository: repository, txManager: txManager, passwords: passwords, tokens: tokens,
		sessionTTL: sessionTTL, ids: ids, clock: clock,
	}
}

func (s *Commands) Register(
	ctx context.Context,
	email, password, userAgent, ipAddress string,
) (string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return "", err
	}
	if len(password) < 8 || len(password) > 72 {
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
	now := s.clock.Now().UTC()
	err = s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		existing, getErr := s.repository.GetUserByEmail(txCtx, email)
		if getErr != nil {
			return getErr
		}
		if existing != nil {
			return ErrEmailExists
		}
		userID := s.ids.New()
		if addErr := s.repository.AddUser(txCtx, User{
			ID: userID, Email: email, PasswordHash: passwordHash,
		}); addErr != nil {
			return addErr
		}
		return s.repository.AddSession(txCtx, Session{
			ID: s.ids.New(), UserID: userID, TokenHash: tokenHash,
			ExpiresAt: now.Add(s.sessionTTL), UserAgent: userAgent, IPAddress: ipAddress,
		})
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *Commands) Login(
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
	now := s.clock.Now().UTC()
	if err = s.repository.AddSession(ctx, Session{
		ID: s.ids.New(), UserID: user.ID, TokenHash: tokenHash,
		ExpiresAt: now.Add(s.sessionTTL), UserAgent: userAgent, IPAddress: ipAddress,
	}); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Commands) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	now := s.clock.Now().UTC()
	return s.repository.RevokeSession(ctx, HashToken(token), now)
}

func (s *Commands) ChangePassword(
	ctx context.Context,
	userID uuid.UUID,
	currentPassword, newPassword string,
) error {
	if len(newPassword) < 8 || len(newPassword) > 72 {
		return ErrInvalidPassword
	}
	user, err := s.repository.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUnauthenticated
	}
	if err = s.passwords.Compare(ctx, user.PasswordHash, currentPassword); err != nil {
		return ErrInvalidCurrentPassword
	}
	if err = s.passwords.Compare(ctx, user.PasswordHash, newPassword); err == nil {
		return ErrPasswordUnchanged
	}
	passwordHash, err := s.passwords.Hash(ctx, newPassword)
	if err != nil {
		return err
	}
	now := s.clock.Now().UTC()
	user.PasswordHash = passwordHash
	user.UpdatedAt = now
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if saveErr := s.repository.SaveUser(txCtx, *user); saveErr != nil {
			return saveErr
		}
		return s.repository.RevokeSessions(txCtx, userID, now)
	})
}

func normalizeEmail(raw string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || len(normalized) > 254 {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}
