package transactions

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"

	accounts "github.com/suljis/fin/internal/modules/accounts"
	categories "github.com/suljis/fin/internal/modules/categories"
	"github.com/suljis/fin/internal/money"
)

const maxRateFractionDigits = 12

func (s *Commands) CreateTransfer(
	ctx context.Context,
	userID uuid.UUID,
	input TransferInput,
) (uuid.UUID, error) {
	now := s.clock.Now().UTC()
	transferID := s.ids.New()
	err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		transfer, err := s.buildTransfer(txCtx, userID, transferID, input, now, now, Transfer{})
		if err != nil {
			return err
		}
		return s.transferRepository.CreateTransfer(txCtx, transfer)
	})
	if err != nil {
		return uuid.Nil, err
	}
	return transferID, nil
}

func (s *Commands) UpdateTransfer(
	ctx context.Context,
	userID, transferID uuid.UUID,
	input TransferInput,
) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.transferRepository.GetTransfer(txCtx, userID, transferID)
		if err != nil {
			return err
		}
		transfer, err := s.buildTransfer(
			txCtx, userID, transferID, input, current.CreatedAt, now, current,
		)
		if err != nil {
			return err
		}
		return s.transferRepository.UpdateTransfer(txCtx, transfer)
	})
}

func (s *Commands) DeleteTransfer(ctx context.Context, userID, transferID uuid.UUID) error {
	now := s.clock.Now().UTC()
	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.transferRepository.DeleteTransfer(txCtx, userID, transferID, now)
	})
}

func (s *Commands) buildTransfer(
	ctx context.Context,
	userID, transferID uuid.UUID,
	input TransferInput,
	createdAt, updatedAt time.Time,
	current Transfer,
) (Transfer, error) {
	if input.SourceAccountID == uuid.Nil || input.DestinationAccountID == uuid.Nil ||
		input.OccurredAt.IsZero() {
		return Transfer{}, ErrInvalidInput
	}
	if input.SourceAccountID == input.DestinationAccountID {
		return Transfer{}, ErrSameAccount
	}

	sourceAccount, err := s.transferAccount(ctx, userID, input.SourceAccountID)
	if err != nil {
		return Transfer{}, err
	}
	destinationAccount, err := s.transferAccount(ctx, userID, input.DestinationAccountID)
	if err != nil {
		return Transfer{}, err
	}
	occurredAt := input.OccurredAt.UTC()
	if occurredAt.Before(sourceAccount.OpeningBalanceAt) ||
		occurredAt.Before(destinationAccount.OpeningBalanceAt) {
		return Transfer{}, ErrBeforeAccountOpening
	}
	if (sourceAccount.Archived && current.Source.AccountID != sourceAccount.UUID) ||
		(destinationAccount.Archived && current.Destination.AccountID != destinationAccount.UUID) {
		return Transfer{}, ErrAccountArchived
	}

	sourceCents, destinationCents, rate, err := transferAmounts(
		sourceAccount.Currency.Code,
		destinationAccount.Currency.Code,
		input.SourceAmount,
		input.DestinationAmount,
		input.ExchangeRate,
	)
	if err != nil {
		return Transfer{}, err
	}

	sourceID, destinationID := current.Source.ID, current.Destination.ID
	if sourceID == uuid.Nil {
		sourceID = s.ids.New()
	}
	if destinationID == uuid.Nil {
		destinationID = s.ids.New()
	}
	transfer := Transfer{
		ID: transferID, UserID: userID, ExchangeRate: rate,
		OccurredAt: occurredAt, Description: strings.TrimSpace(input.Description),
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}
	transfer.Source = transferEntry(
		sourceID, transfer, input.SourceAccountID, Expense, sourceCents, TransferSource,
	)
	transfer.Destination = transferEntry(
		destinationID, transfer, input.DestinationAccountID, Income, destinationCents, TransferDestination,
	)

	if err = s.addCommission(ctx, userID, input, current, &transfer); err != nil {
		return Transfer{}, err
	}
	return transfer, nil
}

func (s *Commands) transferAccount(
	ctx context.Context,
	userID, accountID uuid.UUID,
) (accounts.AccountView, error) {
	account, err := s.accounts.Get(ctx, userID, accountID)
	if errors.Is(err, accounts.ErrNotFound) {
		return accounts.AccountView{}, ErrAccountNotFound
	}
	return account, err
}

func (s *Commands) addCommission(
	ctx context.Context,
	userID uuid.UUID,
	input TransferInput,
	current Transfer,
	transfer *Transfer,
) error {
	amountText := strings.TrimSpace(input.CommissionAmount)
	sideText := strings.TrimSpace(input.CommissionSide)
	if amountText == "" && sideText == "" && input.CommissionCategoryID == uuid.Nil {
		return nil
	}
	if amountText == "" || input.CommissionCategoryID == uuid.Nil {
		return ErrInvalidCommission
	}
	side := CommissionSide(sideText)
	var accountID uuid.UUID
	var currencyCode string
	switch side {
	case CommissionSource:
		accountID = transfer.Source.AccountID
		source, err := s.accounts.Get(ctx, userID, accountID)
		if err != nil {
			return err
		}
		currencyCode = source.Currency.Code
	case CommissionDestination:
		accountID = transfer.Destination.AccountID
		destination, err := s.accounts.Get(ctx, userID, accountID)
		if err != nil {
			return err
		}
		currencyCode = destination.Currency.Code
	default:
		return ErrInvalidCommission
	}
	category, err := s.categories.Get(ctx, userID, input.CommissionCategoryID)
	if errors.Is(err, categories.ErrNotFound) {
		return ErrCategoryNotFound
	}
	if err != nil {
		return err
	}
	if category.Type != categories.Expense {
		return ErrCategoryType
	}
	fee, err := money.Parse(amountText, currencyCode)
	if err != nil {
		return err
	}
	commissionID := uuid.Nil
	if current.Commission != nil {
		commissionID = current.Commission.ID
	}
	if commissionID == uuid.Nil {
		commissionID = s.ids.New()
	}
	entry := transferEntry(
		commissionID, *transfer, accountID, Expense, fee.Cents(), TransferCommission,
	)
	entry.CategoryID = input.CommissionCategoryID
	transfer.Commission = &entry
	transfer.CommissionSide = side
	return nil
}

func transferEntry(
	id uuid.UUID,
	transfer Transfer,
	accountID uuid.UUID,
	t Type,
	amountCents int64,
	role TransferRole,
) Transaction {
	return Transaction{
		ID: id, UserID: transfer.UserID, AccountID: accountID, Type: t,
		AmountCents: amountCents, OccurredAt: transfer.OccurredAt,
		Description: transfer.Description, CreatedAt: transfer.CreatedAt, UpdatedAt: transfer.UpdatedAt,
		TransferID: transfer.ID, TransferRole: role,
	}
}

func transferAmounts(
	sourceCurrency, destinationCurrency, sourceAmount, destinationAmount, rateText string,
) (int64, int64, string, error) {
	sourceText := strings.TrimSpace(sourceAmount)
	destinationText := strings.TrimSpace(destinationAmount)
	rateText = strings.TrimSpace(rateText)
	if sourceCurrency == destinationCurrency {
		if rateText != "" {
			return 0, 0, "", ErrUnexpectedRate
		}
		if sourceText == "" && destinationText == "" {
			return 0, 0, "", ErrTransferValues
		}
		var cents int64
		if sourceText != "" {
			source, err := money.Parse(sourceText, sourceCurrency)
			if err != nil {
				return 0, 0, "", err
			}
			cents = source.Cents()
		}
		if destinationText != "" {
			destination, err := money.Parse(destinationText, destinationCurrency)
			if err != nil {
				return 0, 0, "", err
			}
			if cents != 0 && destination.Cents() != cents {
				return 0, 0, "", ErrDestinationAmount
			}
			cents = destination.Cents()
		}
		return cents, cents, "", nil
	}

	present := 0
	for _, value := range []string{sourceText, destinationText, rateText} {
		if value != "" {
			present++
		}
	}
	if present < 2 {
		return 0, 0, "", ErrTransferValues
	}

	var sourceCents, destinationCents int64
	if sourceText != "" {
		source, err := money.Parse(sourceText, sourceCurrency)
		if err != nil {
			return 0, 0, "", err
		}
		sourceCents = source.Cents()
	}
	if destinationText != "" {
		destination, err := money.Parse(destinationText, destinationCurrency)
		if err != nil {
			return 0, 0, "", err
		}
		destinationCents = destination.Cents()
	}

	if rateText == "" {
		normalized, err := rateFromAmounts(sourceCents, destinationCents)
		if err != nil {
			return 0, 0, "", err
		}
		return sourceCents, destinationCents, normalized, nil
	}
	numerator, denominator, normalized, err := parseRate(rateText)
	if err != nil {
		return 0, 0, "", err
	}
	if sourceCents == 0 {
		sourceCents, err = divideAndRound(destinationCents, numerator, denominator)
		if err != nil {
			return 0, 0, "", err
		}
	}
	expected, err := multiplyAndRound(sourceCents, numerator, denominator)
	if err != nil {
		return 0, 0, "", err
	}
	if destinationCents != 0 && destinationCents != expected {
		return 0, 0, "", ErrDestinationAmount
	}
	return sourceCents, expected, normalized, nil
}

func rateFromAmounts(sourceCents, destinationCents int64) (string, error) {
	rate := new(big.Rat).SetFrac(big.NewInt(destinationCents), big.NewInt(sourceCents))
	normalized := strings.TrimRight(strings.TrimRight(rate.FloatString(maxRateFractionDigits), "0"), ".")
	numerator, denominator, normalized, err := parseRate(normalized)
	if err != nil {
		return "", err
	}
	expected, err := multiplyAndRound(sourceCents, numerator, denominator)
	if err != nil || expected != destinationCents {
		return "", ErrExchangeRateRequired
	}
	return normalized, nil
}

func parseRate(value string) (*big.Int, *big.Int, string, error) {
	value = strings.TrimSpace(value)
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" || strings.HasPrefix(value, "+") ||
		strings.HasPrefix(value, "-") || (len(parts) == 2 && (parts[1] == "" || len(parts[1]) > maxRateFractionDigits)) {
		return nil, nil, "", ErrExchangeRateRequired
	}
	digits := parts[0]
	fractionDigits := 0
	if len(parts) == 2 {
		digits += parts[1]
		fractionDigits = len(parts[1])
	}
	numerator, ok := new(big.Int).SetString(digits, 10)
	if !ok || numerator.Sign() <= 0 {
		return nil, nil, "", ErrExchangeRateRequired
	}
	denominator := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(fractionDigits)), nil)
	whole := strings.TrimLeft(parts[0], "0")
	if whole == "" {
		whole = "0"
	}
	normalized := whole
	if len(parts) == 2 {
		fraction := strings.TrimRight(parts[1], "0")
		if fraction != "" {
			normalized += "." + fraction
		}
	}
	return numerator, denominator, normalized, nil
}

func multiplyAndRound(cents int64, numerator, denominator *big.Int) (int64, error) {
	product := new(big.Int).Mul(big.NewInt(cents), numerator)
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(product, denominator, remainder)
	if new(big.Int).Lsh(remainder, 1).Cmp(denominator) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsInt64() || quotient.Sign() <= 0 {
		return 0, money.ErrInvalidAmount
	}
	return quotient.Int64(), nil
}

func divideAndRound(cents int64, numerator, denominator *big.Int) (int64, error) {
	return multiplyAndRound(cents, denominator, numerator)
}
