package account

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/application/ports"
	"github.com/suljis/fin/internal/domain/account"
)

type CommandHandler struct {
	accountRepository account.Repository
	txManager         ports.TxManager
}

func NewCommandHandler(
	accountRepository account.Repository,
	txManager ports.TxManager,
) *CommandHandler {
	return &CommandHandler{accountRepository: accountRepository, txManager: txManager}
}

type CreateAccountCommand struct {
	Name         string
	CurrencyUUID uuid.UUID
}

type UpdateAccountCommand struct {
	AccountUUID uuid.UUID
	Name        string
}

type ArchiveAccountCommand struct {
	AccountUUID uuid.UUID
}

type UnarchiveAccountCommand struct {
	AccountUUID uuid.UUID
}

type DeleteAccountCommand struct {
	AccountUUID uuid.UUID
}

func (h *CommandHandler) CreateAccount(ctx context.Context, cmd CreateAccountCommand) error {
	account, err := account.NewAccount(cmd.Name, cmd.CurrencyUUID)
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	err = h.txManager.WithTransaction(ctx, func(ctx context.Context) error {
		return h.accountRepository.Add(ctx, account)
	})
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}
	return nil
}

func (h *CommandHandler) UpdateAccount(
	ctx context.Context,
	cmd UpdateAccountCommand,
) error {
	err := h.txManager.WithTransaction(ctx, func(ctx context.Context) error {
		account, err := h.accountRepository.FindByUUID(ctx, cmd.AccountUUID)
		if err != nil {
			return fmt.Errorf("failed to get account: %w", err)
		}

		err = account.SetName(cmd.Name)
		if err != nil {
			return fmt.Errorf("failed to update account name: %w", err)
		}

		return h.accountRepository.Save(ctx, account)
	})
	return err
}

func (h *CommandHandler) ArchiveAccount(
	ctx context.Context,
	cmd ArchiveAccountCommand,
) error {
	err := h.txManager.WithTransaction(ctx, func(ctx context.Context) error {
		a, err := h.accountRepository.FindByUUID(ctx, cmd.AccountUUID)
		if err != nil {
			return fmt.Errorf("failed to get account: %w", err)
		}

		a.Archive()
		return h.accountRepository.Save(ctx, a)
	})
	return err
}

func (h *CommandHandler) UnarchiveAccount(
	ctx context.Context,
	cmd UnarchiveAccountCommand,
) error {
	err := h.txManager.WithTransaction(ctx, func(ctx context.Context) error {
		a, err := h.accountRepository.FindByUUID(ctx, cmd.AccountUUID)
		if err != nil {
			return fmt.Errorf("failed to get account: %w", err)
		}

		a.Unarchive()
		return h.accountRepository.Save(ctx, a)
	})
	return err
}

func (h *CommandHandler) DeleteAccount(
	ctx context.Context,
	cmd DeleteAccountCommand,
) error {
	err := h.txManager.WithTransaction(ctx, func(ctx context.Context) error {
		a, err := h.accountRepository.FindByUUID(ctx, cmd.AccountUUID)
		if err != nil {
			return fmt.Errorf("failed to get account: %w", err)
		}

		a.Delete()
		return h.accountRepository.Save(ctx, a)
	})
	return err
}
