package transactions

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	accounts "github.com/suljis/fin/internal/modules/accounts"
	categories "github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/money"
	"github.com/suljis/fin/internal/transaction"
)

type Commands struct {
	repository         WriteRepository
	transferRepository TransferWriteRepository
	accounts           AccountQueries
	categories         CategoryQueries
	txManager          transaction.Manager
	ids                id.Generator
	clock              clock.Source
}

type AccountQueries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (accounts.AccountView, error)
}

type CategoryQueries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (categories.Category, error)
}

func NewCommands(
	repository WriteRepository,
	accounts AccountQueries,
	categories CategoryQueries,
	txManager transaction.Manager,
	ids id.Generator,
	clock clock.Source,
) *Commands {
	transferRepository, _ := repository.(TransferWriteRepository)
	return &Commands{
		repository: repository, transferRepository: transferRepository,
		accounts: accounts, categories: categories, txManager: txManager,
		ids: ids, clock: clock,
	}
}

func (s *Commands) Create(ctx context.Context, userID uuid.UUID, input Input) (uuid.UUID, error) {
	now := s.clock.Now().UTC()
	var id uuid.UUID
	err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		tx, err := s.build(txCtx, userID, s.ids.New(), input, now, now, false)
		if err != nil {
			return err
		}
		if err = s.repository.Create(txCtx, tx); err != nil {
			return err
		}
		id = tx.ID
		return nil
	})
	return id, err
}

func (s *Commands) Update(ctx context.Context, userID, id uuid.UUID, input Input) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.repository.Get(txCtx, userID, id)
		if err != nil {
			return err
		}
		tx, err := s.build(
			txCtx,
			userID,
			id,
			input,
			current.CreatedAt,
			now,
			input.AccountID == current.AccountID,
		)
		if err != nil {
			return err
		}
		return s.repository.Update(txCtx, tx)
	})
}

func (s *Commands) Delete(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.repository.Delete(ctx, userID, id, now)
}

func (s *Commands) build(
	ctx context.Context,
	userID, id uuid.UUID,
	input Input,
	createdAt, updatedAt time.Time,
	allowArchived bool,
) (Transaction, error) {
	if input.AccountID == uuid.Nil || input.CategoryID == uuid.Nil || input.OccurredAt.IsZero() {
		return Transaction{}, ErrInvalidInput
	}
	t, err := ParseType(input.Type)
	if err != nil {
		return Transaction{}, ErrInvalidInput
	}
	account, err := s.accounts.Get(ctx, userID, input.AccountID)
	if err != nil {
		if errors.Is(err, accounts.ErrNotFound) {
			return Transaction{}, ErrAccountNotFound
		}
		return Transaction{}, err
	}
	if input.OccurredAt.UTC().Before(account.OpeningBalanceAt) {
		return Transaction{}, ErrBeforeAccountOpening
	}
	if account.Archived && !allowArchived {
		return Transaction{}, ErrAccountArchived
	}
	category, err := s.categories.Get(ctx, userID, input.CategoryID)
	if err != nil {
		if errors.Is(err, categories.ErrNotFound) {
			return Transaction{}, ErrCategoryNotFound
		}
		return Transaction{}, err
	}
	amount, err := money.Parse(input.Amount, account.Currency.Code)
	if err != nil {
		return Transaction{}, err
	}
	if Type(category.Type) != t {
		return Transaction{}, ErrCategoryType
	}
	return Transaction{
		ID:          id,
		UserID:      userID,
		AccountID:   input.AccountID,
		CategoryID:  input.CategoryID,
		Type:        t,
		AmountCents: amount.Cents(),
		OccurredAt:  input.OccurredAt.UTC(),
		Description: strings.TrimSpace(
			input.Description,
		),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}
