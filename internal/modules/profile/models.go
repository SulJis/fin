package profile

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("profile not found")
	ErrInvalid  = errors.New("invalid profile")
)

type View struct {
	UserID      uuid.UUID
	Email       string
	FirstName   string
	LastName    string
	DisplayName string
	AvatarURL   string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

type Update struct {
	FirstName   string
	LastName    string
	DisplayName string
	AvatarURL   string
}
