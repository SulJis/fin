package accounts

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type CommandService struct {
	repository Repository
	newID      func() uuid.UUID
	now        func() time.Time
}

type Option func(*CommandService)

func WithIDGenerator(generator func() uuid.UUID) Option {
	return func(service *CommandService) { service.newID = generator }
}

func WithClock(clock func() time.Time) Option {
	return func(service *CommandService) { service.now = clock }
}

func NewCommandService(repository Repository, options ...Option) *CommandService {
	service := &CommandService{repository: repository, newID: uuid.New, now: time.Now}
	for _, option := range options {
		option(service)
	}
	return service
}

func (s *CommandService) Create(ctx context.Context, name, currencyCode string) (uuid.UUID, error) {
	account, err := New(s.newID(), name, currencyCode, s.now())
	if err != nil {
		return uuid.Nil, err
	}
	account, err = s.repository.Add(ctx, account)
	if err != nil {
		return uuid.Nil, err
	}
	return account.ID(), nil
}

func (s *CommandService) Rename(ctx context.Context, id uuid.UUID, name string) error {
	return s.change(ctx, id, func(account *Account) error {
		return account.Rename(name, s.now())
	})
}

func (s *CommandService) Archive(ctx context.Context, id uuid.UUID) error {
	return s.change(ctx, id, func(account *Account) error {
		account.Archive(s.now())
		return nil
	})
}

func (s *CommandService) Unarchive(ctx context.Context, id uuid.UUID) error {
	return s.change(ctx, id, func(account *Account) error {
		account.Unarchive(s.now())
		return nil
	})
}

func (s *CommandService) Delete(ctx context.Context, id uuid.UUID) error {
	account, err := s.repository.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.repository.Remove(ctx, account)
}

func (s *CommandService) change(
	ctx context.Context,
	id uuid.UUID,
	change func(*Account) error,
) error {
	account, err := s.repository.Get(ctx, id)
	if err != nil {
		return err
	}
	if err = change(&account); err != nil {
		return err
	}
	_, err = s.repository.Save(ctx, account)
	return err
}
