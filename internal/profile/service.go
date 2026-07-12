package profile

import (
	"context"
	"errors"
	"net/url"
	"strings"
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

type Repository interface {
	Get(context.Context, uuid.UUID) (View, error)
	Save(context.Context, uuid.UUID, Update) (View, error)
}

type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func (s *Service) Get(ctx context.Context, userID uuid.UUID) (View, error) {
	return s.repository.Get(ctx, userID)
}

func (s *Service) Update(ctx context.Context, userID uuid.UUID, update Update) (View, error) {
	update.FirstName = strings.TrimSpace(update.FirstName)
	update.LastName = strings.TrimSpace(update.LastName)
	update.DisplayName = strings.TrimSpace(update.DisplayName)
	update.AvatarURL = strings.TrimSpace(update.AvatarURL)
	if len(update.FirstName) > 100 || len(update.LastName) > 100 ||
		len(update.DisplayName) > 100 || len(update.AvatarURL) > 2048 {
		return View{}, ErrInvalid
	}
	if update.AvatarURL != "" {
		parsed, err := url.ParseRequestURI(update.AvatarURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return View{}, ErrInvalid
		}
	}
	return s.repository.Save(ctx, userID, update)
}
