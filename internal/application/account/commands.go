package account

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/application/ports"
	"github.com/suljis/fin/internal/domain/account"
	"github.com/suljis/fin/internal/domain/currency"
)

type CommandHandler struct {
	accountRepository  account.Repository
	currencyRepository currency.Repository
	txManager          ports.TxManager
}

func NewCommandHandler(
	accountRepository account.Repository,
	currencyRepository currency.Repository,
	txManager ports.TxManager,
) *CommandHandler {
	return &CommandHandler{
		accountRepository:  accountRepository,
		currencyRepository: currencyRepository,
		txManager:          txManager,
	}
}

type CreateAccountCommand struct {
	Name         string
	CurrencyCode string
}

type CreateAccountResult struct {
	AccountUUID uuid.UUID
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

func (h *CommandHandler) CreateAccount(
	ctx context.Context,
	cmd CreateAccountCommand,
) (CreateAccountResult, error) {
	accCurrency, err := h.currencyRepository.FindByCode(ctx, cmd.CurrencyCode)
	if err != nil {
		return CreateAccountResult{}, fmt.Errorf("failed to resolve currency by code: %w", err)
	}

	account, err := account.NewAccount(cmd.Name, accCurrency.UUID)
	if err != nil {
		return CreateAccountResult{}, fmt.Errorf("failed to create account: %w", err)
	}

	err = h.txManager.WithTransaction(ctx, func(ctx context.Context) error {
		return h.accountRepository.Add(ctx, account)
	})
	if err != nil {
		return CreateAccountResult{}, fmt.Errorf("failed to create account: %w", err)
	}
	return CreateAccountResult{AccountUUID: account.UUID()}, nil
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
