package transactions

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/pagination"
)

type Queries struct {
	repository         ReadRepository
	transferRepository TransferReadRepository
	ledgerRepository   LedgerReadRepository
}

func NewQueries(repository ReadRepository) *Queries {
	transferRepository, _ := repository.(TransferReadRepository)
	ledgerRepository, _ := repository.(LedgerReadRepository)
	return &Queries{
		repository: repository, transferRepository: transferRepository, ledgerRepository: ledgerRepository,
	}
}

func (s *Queries) ListLedger(
	ctx context.Context,
	userID uuid.UUID,
	filter Filter,
	page pagination.Page,
) (pagination.Result[LedgerEvent], error) {
	return s.ledgerRepository.ListLedger(ctx, userID, filter, page)
}

func (s *Queries) Get(ctx context.Context, userID, id uuid.UUID) (View, error) {
	return s.repository.GetView(ctx, userID, id)
}

func (s *Queries) List(
	ctx context.Context,
	userID uuid.UUID,
	filter Filter,
	page pagination.Page,
) (pagination.Result[View], error) {
	return s.repository.List(ctx, userID, filter, page)
}

func (s *Queries) ListAccountActivity(
	ctx context.Context,
	userID, accountID uuid.UUID,
	page pagination.Page,
) (pagination.Result[View], error) {
	return s.repository.ListAccountActivity(ctx, userID, accountID, page)
}

func (s *Queries) GetTransfer(ctx context.Context, userID, id uuid.UUID) (TransferView, error) {
	return s.transferRepository.GetTransferView(ctx, userID, id)
}

func (s *Queries) LatestRate(
	ctx context.Context,
	userID, sourceAccountID, destinationAccountID uuid.UUID,
	asOf time.Time,
) (RateSuggestion, error) {
	return s.transferRepository.LatestRate(ctx, userID, sourceAccountID, destinationAccountID, asOf.UTC())
}
