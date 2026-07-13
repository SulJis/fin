package commands

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/transaction"
)

type CommandService struct {
	repository accounts.Repository
	txManager  transaction.Manager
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

func NewService(
	repository accounts.Repository,
	txManager transaction.Manager,
	options ...Option,
) *CommandService {
	service := &CommandService{
		repository: repository, txManager: txManager, newID: uuid.New, now: time.Now,
	}
	for _, option := range options {
		option(service)
	}
	return service
}

func (s *CommandService) Create(ctx context.Context, name, currencyCode string) (uuid.UUID, error) {
	account, err := accounts.New(s.newID(), name, currencyCode, s.now())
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
	return s.change(ctx, id, func(account *accounts.Account) error {
		return account.Rename(name, s.now())
	})
}

func (s *CommandService) Archive(ctx context.Context, id uuid.UUID) error {
	return s.change(ctx, id, func(account *accounts.Account) error {
		account.Archive(s.now())
		return nil
	})
}

func (s *CommandService) Unarchive(ctx context.Context, id uuid.UUID) error {
	return s.change(ctx, id, func(account *accounts.Account) error {
		account.Unarchive(s.now())
		return nil
	})
}

func (s *CommandService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		account, err := s.repository.Get(txCtx, id)
		if err != nil {
			return err
		}
		return s.repository.Remove(txCtx, account)
	})
}

func (s *CommandService) change(
	ctx context.Context,
	id uuid.UUID,
	change func(*accounts.Account) error,
) error {
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		account, err := s.repository.Get(txCtx, id)
		if err != nil {
			return err
		}
		if err = change(&account); err != nil {
			return err
		}
		_, err = s.repository.Save(txCtx, account)
		return err
	})
}
