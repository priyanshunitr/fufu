package services

import (
	"context"
	"errors"
	"testing"

	"fufu/backend/internal/models"
)

func TestCreateCommunityChecksAccessBeforeReadingInput(t *testing.T) {
	service := New(nil, Options{}).CommunityAdmin
	for _, tc := range []struct {
		actor models.Identity
		want  string
	}{
		{models.Identity{Role: "member"}, "forbidden"},
		{models.Identity{Role: "moderator", Elevated: true}, "forbidden"},
		{models.Identity{Role: "admin"}, "step_up_required"},
		{models.Identity{Role: "admin", Elevated: true}, "invalid_input"},
	} {
		t.Run(tc.actor.Role+"_"+tc.want, func(t *testing.T) {
			called := false
			_, err := service.CreateCommunity(context.Background(), tc.actor, func() (models.CommunityInput, error) {
				called = true
				return models.CommunityInput{}, Bad("Malformed input.")
			})
			var failure Failure
			if !errors.As(err, &failure) || failure.Code != tc.want || called != (tc.want == "invalid_input") {
				t.Fatalf("got %v, read input %v, want %s", err, called, tc.want)
			}
		})
	}
}
