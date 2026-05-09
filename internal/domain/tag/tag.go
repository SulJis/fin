package tag

import (
	"time"

	"github.com/google/uuid"
)

type Tag struct {
	uuid      uuid.UUID
	name      string
	createdAt time.Time
	updatedAt time.Time
	deletedAt time.Time
}
