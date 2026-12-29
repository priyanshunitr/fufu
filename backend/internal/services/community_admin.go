package services

import (
	"context"
	"regexp"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type CommunityAdminService struct {
	*dependencies
}

// A scoped moderator can only review content in communities assigned to them.
func (a *dependencies) moderator(ctx context.Context, actor models.Identity) error {
	if !actor.Elevated {
		return forbidden
	}
	if actor.Role != "member" {
		return nil
	}
	ok, err := repositories.IsCommunityModerator(ctx, a.DB, actor.ID)
	if err != nil {
		return err
	}
	if !ok {
		return forbidden
	}
	return nil
}

func (a *CommunityAdminService) CreateCommunity(ctx context.Context, actor models.Identity, read func() (models.CommunityInput, error)) (string, error) {
	if err := a.staff(actor); err != nil {
		return "", err
	}
	if actor.Role != "admin" {
		return "", forbidden
	}
	in, err := read()
	if err != nil {
		return "", err
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{2,39}$`).MatchString(in.Slug) || !bounded(in.Name, 2, 50) || !bounded(in.Description, 1, 500) || !bounded(in.Rules, 1, 2000) {
		return "", Bad("Check the community name, slug, description and rules.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	id, err := repositories.CreateCommunity(ctx, tx, in.Slug, in.Name, in.Description, in.Rules)
	if err != nil {
		return "", err
	}
	if err = repositories.LogCommunityCreation(ctx, tx, actor.ID, id+": "+in.Name); err != nil {
		return "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return id, nil
}

func (a *CommunityAdminService) EditCommunity(ctx context.Context, actor models.Identity, resourceID string, read func() (models.CommunityInput, error)) error {
	if err := a.staff(actor); err != nil {
		return err
	}
	if actor.Role != "admin" {
		return forbidden
	}
	if !validID(resourceID) {
		return Missing
	}
	in, err := read()
	if err != nil {
		return err
	}
	if !bounded(in.Name, 2, 50) || !bounded(in.Description, 1, 500) || !bounded(in.Rules, 1, 2000) || (in.Status != "active" && in.Status != "archived") {
		return Bad("Check the community fields.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	result, err := repositories.EditCommunity(ctx, tx, resourceID, in.Name, in.Description, in.Rules, in.Status)
	if err != nil {
		return err
	}
	if result != 1 {
		return Missing
	}
	err = repositories.LogCommunityEdit(ctx, tx, actor.ID, resourceID+": "+in.Status)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
