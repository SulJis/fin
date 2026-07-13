package commands

import (
	"context"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/profile"
)

type Service struct{ repository profile.Repository }

func NewService(repository profile.Repository) *Service { return &Service{repository: repository} }

func (s *Service) Update(ctx context.Context, userID uuid.UUID, update profile.Update) (profile.View, error) {
	update.FirstName = strings.TrimSpace(update.FirstName)
	update.LastName = strings.TrimSpace(update.LastName)
	update.DisplayName = strings.TrimSpace(update.DisplayName)
	update.AvatarURL = strings.TrimSpace(update.AvatarURL)
	if len(update.FirstName) > 100 || len(update.LastName) > 100 ||
		len(update.DisplayName) > 100 || len(update.AvatarURL) > 2048 {
		return profile.View{}, profile.ErrInvalid
	}
	if update.AvatarURL != "" {
		parsed, err := url.ParseRequestURI(update.AvatarURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return profile.View{}, profile.ErrInvalid
		}
	}
	return s.repository.Save(ctx, userID, update)
}
