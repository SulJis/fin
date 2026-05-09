package transaction

import (
	"time"

	"github.com/google/uuid"
	"github.com/suljis/fin/internal/domain/money"
)

type TransactionType string

const (
	TransactionTypeIncome   TransactionType = "income"
	TransactionTypeExpense  TransactionType = "expense"
	TransactionTypeTransfer TransactionType = "transfer"
)

type Transaction struct {
	uuid              uuid.UUID
	accountUUID       uuid.UUID
	transactionAmount money.Money
	commissionAmount  money.Money
	description       string
	transactionType   TransactionType
	tagUUIDs          []uuid.UUID
	transactionDate   time.Time
	createdAt         time.Time
	updatedAt         time.Time
	deletedAt         time.Time
}
