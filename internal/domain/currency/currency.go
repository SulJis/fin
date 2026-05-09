package currency

import (
	"time"

	"github.com/google/uuid"
)

type Currency struct {
	UUID      uuid.UUID
	Name      string
	Symbol    string
	Code      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
