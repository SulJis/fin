package commands

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/modules/accounts"
	"github.com/suljis/fin/internal/transaction"
)

type CommandService struct {
	repository accounts.Repository
	txManager  transaction.Manager
	ids        id.Generator
	clock      clock.Source
}

func NewService(
	repository accounts.Repository,
	txManager transaction.Manager,
	ids id.Generator,
	clock clock.Source,
) *CommandService {
	return &CommandService{repository: repository, txManager: txManager, ids: ids, clock: clock}
}

func (s *CommandService) Create(ctx context.Context, userID uuid.UUID, input accounts.Input) (uuid.UUID, error) {
	now := s.clock.Now().UTC()
	account, err := accounts.NewOwned(s.ids.New(), userID, input, now)
	if err != nil {
		return uuid.Nil, err
	}
	account, err = s.repository.Add(ctx, account)
	if err != nil {
		return uuid.Nil, err
	}
	return account.ID(), nil
}

func (s *CommandService) Update(ctx context.Context, userID, id uuid.UUID, input accounts.Input) error {
	now := s.clock.Now().UTC()
	return s.change(ctx, userID, id, func(account *accounts.Account) error {
		return account.Update(input, now)
	})
}

func (s *CommandService) Archive(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.change(ctx, userID, id, func(account *accounts.Account) error {
		account.Archive(now)
		return nil
	})
}

func (s *CommandService) Unarchive(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.change(ctx, userID, id, func(account *accounts.Account) error {
		account.Unarchive(now)
		return nil
	})
}

func (s *CommandService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		account, err := s.repository.Get(txCtx, userID, id)
		if err != nil {
			return err
		}
		return s.repository.Remove(txCtx, account)
	})
}

func (s *CommandService) change(
	ctx context.Context, userID, id uuid.UUID,
	change func(*accounts.Account) error,
) error {
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		account, err := s.repository.Get(txCtx, userID, id)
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
