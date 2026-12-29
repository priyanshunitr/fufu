package services

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type DatingService struct {
	*dependencies
}

func (a *DatingService) PauseDiscovery(ctx context.Context, actor models.Identity) error {
	return repositories.PauseDiscovery(ctx, a.DB, actor.ID)
}

func (a *DatingService) ResetPasses(ctx context.Context, actor models.Identity) error {
	return repositories.ResetPasses(ctx, a.DB, actor.ID)
}

func (a *DatingService) Likes(ctx context.Context, actor models.Identity, filter, rawCursor string) (*models.Page, error) {
	if filter != "sent" && filter != "received" && filter != "matches" {
		return nil, Bad("Choose sent, received or matches.")
	}
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}
	return repositories.Likes(ctx, a.DB, actor.ID, filter, t, id)
}

func (a *DatingService) UndoLike(ctx context.Context, actor models.Identity, target string) error {
	if !validID(target) || target == actor.ID {
		return Missing
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = repositories.LockPair(ctx, tx, actor.ID, target); err != nil {
		return err
	}
	if err = repositories.UndoLike(ctx, tx, actor.ID, target); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (a *DatingService) OwnDating(ctx context.Context, actor models.Identity) (json.RawMessage, error) {
	return repositories.DatingSettings(ctx, a.DB, actor.ID)
}

func genderOK(v string) bool { return v == "man" || v == "woman" || v == "nonbinary" }

func (a *DatingService) SaveDating(ctx context.Context, actor models.Identity, in models.DatingInput) error {
	if err := a.screenText(in.Bio, in.Prompt); err != nil {
		return err
	}
	if !genderOK(in.Gender) || len(in.InterestedIn) < 1 || len(in.InterestedIn) > 3 || in.MinAge < 18 || in.MaxAge > 120 || in.MinAge > in.MaxAge || !bounded(in.Bio, 0, 500) || !bounded(in.Prompt, 0, 300) || (in.Intention != "relationship" && in.Intention != "casual" && in.Intention != "figuring_it_out") {
		return Bad("Check your profile and preferences. Age limits must be 18–120.")
	}
	seen := map[string]bool{}
	for _, v := range in.InterestedIn {
		if !genderOK(v) || seen[v] {
			return Bad("Choose valid preferences.")
		}
		seen[v] = true
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	id, err := repositories.LockUser(ctx, tx, actor.ID)
	if err != nil {
		return err
	}
	if in.Discoverable {
		hasPhoto, err := repositories.HasPhoto(ctx, tx, id)
		if err != nil {
			return err
		}
		if !hasPhoto || !bounded(in.Bio, 10, 500) {
			return Bad("Add a photo and a bio of at least 10 characters before enabling discovery.")
		}
	}
	err = repositories.SaveDatingSettings(ctx, tx, id, strings.TrimSpace(in.Bio), strings.TrimSpace(in.Prompt), in.Gender, in.InterestedIn, in.MinAge, in.MaxAge, in.Intention, in.Discoverable, in.ShowCommunities)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (a *DatingService) Discovery(ctx context.Context, actor models.Identity, after string) (*models.Page, error) {
	if after != "" && !validID(after) {
		return nil, Bad("Invalid discovery cursor.")
	}
	return repositories.Discovery(ctx, a.DB, actor.ID, after)
}

func (a *DatingService) DatingProfile(ctx context.Context, actor models.Identity, resourceID string) (json.RawMessage, error) {
	if !validID(resourceID) {
		return nil, Missing
	}
	return repositories.DatingProfile(ctx, a.DB, actor.ID, resourceID)
}

func (a *DatingService) DatingAction(ctx context.Context, actor models.Identity, in models.DatingActionInput) (*string, error) {
	if !validID(in.TargetID) || in.TargetID == actor.ID || (in.Action != "like" && in.Action != "pass") {
		return nil, Bad("Choose a person and an action.")
	}
	if err := a.limit(ctx, "dating:"+actor.ID, 100, 24*time.Hour); err != nil {
		return nil, err
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err = repositories.LockPair(ctx, tx, actor.ID, in.TargetID); err != nil {
		return nil, err
	}
	allowed, err := repositories.DatingVisible(ctx, tx, actor.ID, in.TargetID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, Missing
	}
	existing, err := repositories.PreviousAction(ctx, tx, actor.ID, in.TargetID)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}
	if err == nil && existing != in.Action {
		return nil, Bad("This decision has already been recorded.")
	}
	err = repositories.RecordAction(ctx, tx, actor.ID, in.TargetID, in.Action)
	if err != nil {
		return nil, err
	}
	var matchID *string
	if in.Action == "like" {
		mutual, err := repositories.ReciprocalLike(ctx, tx, actor.ID, in.TargetID)
		if err != nil {
			return nil, err
		}
		if mutual {
			id, err := repositories.CreateMatch(ctx, tx, actor.ID, in.TargetID)
			if err != nil {
				return nil, err
			}
			matchID = &id
			err = repositories.NotifyMatch(ctx, tx, actor.ID, in.TargetID, id)
			if err != nil {
				return nil, err
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return matchID, nil
}

func (a *DatingService) Matches(ctx context.Context, actor models.Identity, rawCursor string) (*models.Page, error) {
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}
	return repositories.Matches(ctx, a.DB, actor.ID, t, id)
}

func (a *DatingService) Unmatch(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	other, err := repositories.OtherParticipant(ctx, tx, actor.ID, resourceID)
	if err != nil {
		return err
	}
	if err = repositories.LockPair(ctx, tx, actor.ID, other); err != nil {
		return err
	}
	err = repositories.EndMatch(ctx, tx, resourceID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
