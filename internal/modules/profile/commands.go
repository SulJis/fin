package profile

import (
	"context"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

type Commands struct{ repository WriteRepository }

func NewCommands(repository WriteRepository) *Commands { return &Commands{repository: repository} }

func (s *Commands) Update(ctx context.Context, userID uuid.UUID, update Update) (View, error) {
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
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.Host == "" {
			return View{}, ErrInvalid
		}
	}
	return s.repository.Save(ctx, userID, update)
}
