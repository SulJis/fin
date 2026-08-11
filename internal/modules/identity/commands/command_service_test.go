package commands

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/identity"
)

type repositoryFake struct {
	user          *identity.User
	principal     identity.Principal
	addedUser     identity.User
	savedUser     identity.User
	session       identity.Session
	revoked       []byte
	revokedUserID uuid.UUID
	revokedAt     time.Time
	err           error
}

func (r *repositoryFake) GetUser(context.Context, uuid.UUID) (*identity.User, error) {
	return r.user, r.err
}

func (r *repositoryFake) GetUserByEmail(context.Context, string) (*identity.User, error) {
	return r.user, r.err
}

func (r *repositoryFake) AddUser(_ context.Context, user identity.User) error {
	r.addedUser = user
	return r.err
}

func (r *repositoryFake) SaveUser(_ context.Context, user identity.User) error {
	r.savedUser = user
	return r.err
}

func (r *repositoryFake) AddSession(_ context.Context, session identity.Session) error {
	r.session = session
	return r.err
}

func (r *repositoryFake) GetPrincipalBySessionHash(
	context.Context,
	[]byte,
	time.Time,
) (identity.Principal, error) {
	return r.principal, r.err
}

func (r *repositoryFake) RevokeSession(_ context.Context, hash []byte, _ time.Time) error {
	r.revoked = hash
	return r.err
}

func (r *repositoryFake) RevokeSessions(_ context.Context, userID uuid.UUID, now time.Time) error {
	r.revokedUserID = userID
	r.revokedAt = now
	return r.err
}

type txFake struct{ called bool }

func (t *txFake) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	t.called = true
	return fn(ctx)
}

type passwordFake struct{ compareErr error }

func (passwordFake) Hash(context.Context, string) (string, error)    { return "hash", nil }
func (p passwordFake) Compare(context.Context, string, string) error { return p.compareErr }

type tokenFake struct{}

func (tokenFake) Generate() (string, []byte, error) { return "token", []byte("hash"), nil }

type passwordChangeFake struct{ hashedPassword string }

func (p *passwordChangeFake) Hash(_ context.Context, password string) (string, error) {
	p.hashedPassword = password
	return "replacement-hash", nil
}

func (*passwordChangeFake) Compare(_ context.Context, _ string, password string) error {
	if password == "current-password" {
		return nil
	}
	return errors.New("password mismatch")
}

func TestRegisterCreatesUserAndSessionInOneTransaction(t *testing.T) {
	repository := &repositoryFake{}
	txManager := &txFake{}
	now := time.Date(2026, 7, 12, 10, 0, 0, 0, time.UTC)
	service := NewService(
		repository, txManager, passwordFake{}, tokenFake{}, 24*time.Hour,
		id.GeneratorFunc(func() uuid.UUID { return uuid.MustParse("10000000-0000-0000-0000-000000000001") }),
		clock.SourceFunc(func() time.Time { return now }),
	)

	token, err := service.Register(
		context.Background(), " USER@example.com ", "long-enough-password", "agent", "127.0.0.1",
	)
	if err != nil {
		t.Fatal(err)
	}
	if token != "token" || !txManager.called || repository.addedUser.Email != "user@example.com" {
		t.Fatalf(
			"unexpected registration: token=%q tx=%t user=%+v",
			token, txManager.called, repository.addedUser,
		)
	}
	if repository.session.UserID != repository.addedUser.ID ||
		!repository.session.ExpiresAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("unexpected session: %+v", repository.session)
	}
}

func TestRegisterRejectsInvalidInputAndDuplicateEmail(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		user     *identity.User
		want     error
	}{
		{name: "email", email: "invalid", password: "long-enough-password", want: identity.ErrInvalidEmail},
		{name: "password", email: "user@example.com", password: "short", want: identity.ErrInvalidPassword},
		{
			name: "duplicate", email: "user@example.com", password: "long-enough-password",
			user: &identity.User{}, want: identity.ErrEmailExists,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &repositoryFake{user: test.user}
			service := NewService(
				repository, &txFake{},
				passwordFake{}, tokenFake{}, time.Hour,
				id.GeneratorFunc(id.New), clock.SourceFunc(clock.Now),
			)
			_, err := service.Register(context.Background(), test.email, test.password, "", "")
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}
}

func TestRegisterAcceptsEightCharacterPassword(t *testing.T) {
	service := NewService(
		&repositoryFake{}, &txFake{}, passwordFake{}, tokenFake{}, time.Hour,
		id.GeneratorFunc(id.New), clock.SourceFunc(clock.Now),
	)
	if _, err := service.Register(
		context.Background(), "user@example.com", "12345678", "", "",
	); err != nil {
		t.Fatalf("expected eight-character password to be accepted, got %v", err)
	}
}

func TestLoginDoesNotRevealWhetherEmailOrPasswordFailed(t *testing.T) {
	for _, repository := range []*repositoryFake{
		{},
		{user: &identity.User{PasswordHash: "hash"}},
	} {
		service := NewService(
			repository, &txFake{},
			passwordFake{compareErr: errors.New("mismatch")}, tokenFake{}, time.Hour,
			id.GeneratorFunc(id.New), clock.SourceFunc(clock.Now),
		)
		_, err := service.Login(context.Background(), "user@example.com", "wrong", "", "")
		if !errors.Is(err, identity.ErrInvalidCredentials) {
			t.Fatalf("expected invalid credentials, got %v", err)
		}
	}
}

func TestChangePasswordSavesHashAndRevokesSessionsInOneTransaction(t *testing.T) {
	userID := uuid.New()
	repository := &repositoryFake{user: &identity.User{
		ID: userID, Email: "user@example.com", PasswordHash: "current-hash",
	}}
	txManager := &txFake{}
	passwords := &passwordChangeFake{}
	now := time.Date(2026, 7, 31, 12, 0, 0, 0, time.FixedZone("EEST", 3*60*60))
	service := NewService(
		repository, txManager, passwords, tokenFake{}, time.Hour,
		id.GeneratorFunc(id.New), clock.SourceFunc(func() time.Time { return now }),
	)

	err := service.ChangePassword(
		context.Background(), userID, "current-password", "replacement-password",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !txManager.called {
		t.Fatal("expected password save and session revocation to request a transaction")
	}
	if passwords.hashedPassword != "replacement-password" ||
		repository.savedUser.PasswordHash != "replacement-hash" {
		t.Fatalf("unexpected password save: hashed=%q user=%+v", passwords.hashedPassword, repository.savedUser)
	}
	if repository.revokedUserID != userID || !repository.revokedAt.Equal(now.UTC()) ||
		!repository.savedUser.UpdatedAt.Equal(now.UTC()) {
		t.Fatalf(
			"unexpected revocation: user=%s revoked=%s updated=%s",
			repository.revokedUserID, repository.revokedAt, repository.savedUser.UpdatedAt,
		)
	}
}

func TestChangePasswordRejectsInvalidCredentialsAndPassword(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name        string
		current     string
		newPassword string
		want        error
	}{
		{name: "short new password", current: "current-password", newPassword: "short", want: identity.ErrInvalidPassword},
		{name: "wrong current password", current: "wrong-password", newPassword: "replacement-password", want: identity.ErrInvalidCurrentPassword},
		{name: "unchanged password", current: "current-password", newPassword: "current-password", want: identity.ErrPasswordUnchanged},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			txManager := &txFake{}
			service := NewService(
				&repositoryFake{user: &identity.User{ID: userID, PasswordHash: "current-hash"}},
				txManager, &passwordChangeFake{}, tokenFake{}, time.Hour,
				id.GeneratorFunc(id.New), clock.SourceFunc(clock.Now),
			)
			err := service.ChangePassword(context.Background(), userID, test.current, test.newPassword)
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
			if txManager.called {
				t.Fatal("did not expect rejected password change to start a transaction")
			}
		})
	}
}
