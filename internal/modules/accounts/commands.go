package accounts

import (
	"context"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	"github.com/suljis/fin/internal/transaction"
)

type Commands struct {
	repository WriteRepository
	txManager  transaction.Manager
	ids        id.Generator
	clock      clock.Source
}

func NewCommands(
	repository WriteRepository,
	txManager transaction.Manager,
	ids id.Generator,
	clock clock.Source,
) *Commands {
	return &Commands{repository: repository, txManager: txManager, ids: ids, clock: clock}
}

func (s *Commands) Create(
	ctx context.Context,
	userID uuid.UUID,
	input CreateInput,
) (uuid.UUID, error) {
	now := s.clock.Now().UTC()
	account, err := NewOwned(s.ids.New(), userID, input, now)
	if err != nil {
		return uuid.Nil, err
	}
	account, err = s.repository.Add(ctx, account)
	if err != nil {
		return uuid.Nil, err
	}
	return account.ID(), nil
}

func (s *Commands) Update(ctx context.Context, userID, id uuid.UUID, input UpdateInput) error {
	now := s.clock.Now().UTC()
	return s.change(ctx, userID, id, func(account *Account) error {
		return account.Update(input, now)
	})
}

func (s *Commands) Archive(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.change(ctx, userID, id, func(account *Account) error {
		account.Archive(now)
		return nil
	})
}

func (s *Commands) Unarchive(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.change(ctx, userID, id, func(account *Account) error {
		account.Unarchive(now)
		return nil
	})
}

func (s *Commands) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		account, err := s.repository.Get(txCtx, userID, id)
		if err != nil {
			return err
		}
		return s.repository.Remove(txCtx, account)
	})
}

func (s *Commands) change(
	ctx context.Context, userID, id uuid.UUID,
	change func(*Account) error,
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
