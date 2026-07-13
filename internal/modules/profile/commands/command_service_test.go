package commands_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/suljis/fin/internal/modules/profile"
	"github.com/suljis/fin/internal/modules/profile/commands"
)

type repositoryFake struct{ saved profile.Update }

func (r *repositoryFake) Get(context.Context, uuid.UUID) (profile.View, error) {
	return profile.View{}, nil
}

func (r *repositoryFake) Save(
	_ context.Context,
	_ uuid.UUID,
	update profile.Update,
) (profile.View, error) {
	r.saved = update
	return profile.View{DisplayName: update.DisplayName}, nil
}

func TestUpdateNormalizesProfileAndValidatesAvatarURL(t *testing.T) {
	repository := &repositoryFake{}
	service := commands.NewService(repository)
	view, err := service.Update(context.Background(), uuid.New(), profile.Update{
		DisplayName: "  Ada  ", AvatarURL: "https://example.com/avatar.png",
	})
	if err != nil || view.DisplayName != "Ada" || repository.saved.DisplayName != "Ada" {
		t.Fatalf("unexpected update: %+v, %+v, %v", view, repository.saved, err)
	}

	_, err = service.Update(
		context.Background(), uuid.New(), profile.Update{AvatarURL: "javascript:alert(1)"},
	)
	if !errors.Is(err, profile.ErrInvalid) {
		t.Fatalf("expected invalid profile, got %v", err)
	}
}
