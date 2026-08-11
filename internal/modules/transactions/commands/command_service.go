package commands

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/clock"
	"github.com/suljis/fin/internal/id"
	accountqueries "github.com/suljis/fin/internal/modules/accounts/queries"
	categoryqueries "github.com/suljis/fin/internal/modules/categories/queries"
	"github.com/suljis/fin/internal/modules/transactions"
	"github.com/suljis/fin/internal/money"
	"github.com/suljis/fin/internal/transaction"
)

type Service struct {
	repository transactions.Repository
	accounts   AccountQueries
	categories CategoryQueries
	txManager  transaction.Manager
	ids        id.Generator
	clock      clock.Source
}

type AccountQueries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (accountqueries.AccountView, error)
}

type CategoryQueries interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (categoryqueries.Category, error)
}

func NewService(
	repository transactions.Repository,
	accounts AccountQueries,
	categories CategoryQueries,
	txManager transaction.Manager,
	ids id.Generator,
	clock clock.Source,
) *Service {
	return &Service{
		repository: repository, accounts: accounts, categories: categories, txManager: txManager,
		ids: ids, clock: clock,
	}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, input transactions.Input) (uuid.UUID, error) {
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

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, input transactions.Input) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.repository.Get(txCtx, userID, id)
		if err != nil {
			return err
		}
		tx, err := s.build(txCtx, userID, id, input, current.CreatedAt, now, input.AccountID == current.AccountID)
		if err != nil {
			return err
		}
		return s.repository.Update(txCtx, tx)
	})
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.repository.Delete(ctx, userID, id, now)
}

func (s *Service) build(
	ctx context.Context,
	userID, id uuid.UUID,
	input transactions.Input,
	createdAt, updatedAt time.Time,
	allowArchived bool,
) (transactions.Transaction, error) {
	if input.AccountID == uuid.Nil || input.CategoryID == uuid.Nil || input.OccurredAt.IsZero() {
		return transactions.Transaction{}, transactions.ErrInvalidInput
	}
	t, err := transactions.ParseType(input.Type)
	if err != nil {
		return transactions.Transaction{}, transactions.ErrInvalidInput
	}
	account, err := s.accounts.Get(ctx, userID, input.AccountID)
	if err != nil {
		if errors.Is(err, accountqueries.ErrNotFound) {
			return transactions.Transaction{}, transactions.ErrAccountNotFound
		}
		return transactions.Transaction{}, err
	}
	if input.OccurredAt.UTC().Before(account.OpeningBalanceAt) {
		return transactions.Transaction{}, transactions.ErrBeforeAccountOpening
	}
	if account.Archived && !allowArchived {
		return transactions.Transaction{}, transactions.ErrAccountArchived
	}
	category, err := s.categories.Get(ctx, userID, input.CategoryID)
	if err != nil {
		if errors.Is(err, categoryqueries.ErrNotFound) {
			return transactions.Transaction{}, transactions.ErrCategoryNotFound
		}
		return transactions.Transaction{}, err
	}
	amount, err := money.Parse(input.Amount, account.Currency.Code)
	if err != nil {
		return transactions.Transaction{}, err
	}
	if transactions.Type(category.Type) != t {
		return transactions.Transaction{}, transactions.ErrCategoryType
	}
	return transactions.Transaction{
		ID: id, UserID: userID, AccountID: input.AccountID, CategoryID: input.CategoryID,
		Type: t, AmountCents: amount.Cents(), OccurredAt: input.OccurredAt.UTC(),
		Description: strings.TrimSpace(input.Description), CreatedAt: createdAt, UpdatedAt: updatedAt,
	}, nil
}
