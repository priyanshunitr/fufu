package services

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type CommunityService struct {
	*dependencies
}

func (a *CommunityService) Communities(ctx context.Context, actor models.Identity) (*models.Page, error) {
	return repositories.Communities(ctx, a.DB, actor.ID, actor.Role)
}

func (a *CommunityService) Community(ctx context.Context, actor models.Identity, resourceID string) (json.RawMessage, error) {
	if !validID(resourceID) {
		return nil, Missing
	}
	return repositories.Community(ctx, a.DB, actor.ID, resourceID)
}

func (a *CommunityService) Join(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	status, err := repositories.CommunityStatus(ctx, a.DB, resourceID)
	if err != nil {
		return err
	}
	if status != "active" {
		return Bad("This community is archived.")
	}
	return repositories.JoinCommunity(ctx, a.DB, resourceID, actor.ID)
}

func (a *CommunityService) Leave(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	return repositories.LeaveCommunity(ctx, a.DB, resourceID, actor.ID)
}

func (a *CommunityService) membership(ctx context.Context, actor models.Identity, id string, writeAccess bool) error {
	if !validID(id) {
		return Missing
	}
	status, err := repositories.MembershipStatus(ctx, a.DB, id, actor.ID)
	if err != nil {
		return Missing
	}
	if writeAccess && status != "active" {
		return Bad("This community is archived and read-only.")
	}
	return nil
}

func (a *CommunityService) Feed(ctx context.Context, actor models.Identity, rawCursor string, filter string) (*models.Page, error) {
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}

	if filter != "" && !validID(filter) {
		return nil, Bad("Invalid community.")
	}
	return repositories.Feed(ctx, a.DB, actor.ID, t, id, filter)
}

func (a *CommunityService) CommunityPosts(ctx context.Context, actor models.Identity, resourceID string, rawCursor string) (*models.Page, error) {
	if err := a.membership(ctx, actor, resourceID, false); err != nil {
		return nil, err
	}
	return a.Feed(ctx, actor, rawCursor, resourceID)
}

func (a *CommunityService) Post(ctx context.Context, actor models.Identity, resourceID string) (json.RawMessage, error) {
	if !validID(resourceID) {
		return nil, Missing
	}
	return repositories.Post(ctx, a.DB, actor.ID, resourceID)
}

func (a *CommunityService) OwnPosts(ctx context.Context, actor models.Identity, rawCursor string) (*models.Page, error) {
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}
	return repositories.OwnPosts(ctx, a.DB, actor.ID, t, id)
}

func contentOK(text string, max int) bool {
	return bounded(text, 1, max) && !strings.ContainsRune(text, '\x00')
}

func (a *CommunityService) CreatePost(ctx context.Context, actor models.Identity, resourceID string, read func() (models.CreatePostInput, error)) (string, error) {
	if err := a.membership(ctx, actor, resourceID, true); err != nil {
		return "", err
	}
	if err := a.limit(ctx, "posts:"+actor.ID, 10, time.Hour); err != nil {
		return "", err
	}
	in, err := read()
	if err != nil {
		return "", err
	}
	if err := a.screenText(in.Title, in.Body); err != nil {
		return "", err
	}
	if !bounded(in.Title, 0, 120) || !contentOK(in.Body, 4000) || !validID(in.ClientID) {
		return "", Bad("Add a post of 1–4,000 characters and a valid request ID.")
	}
	id, err := repositories.InsertPost(ctx, a.DB, resourceID, actor.ID, strings.TrimSpace(in.Title), strings.TrimSpace(in.Body), in.ClientID)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (a *CommunityService) EditPost(ctx context.Context, actor models.Identity, resourceID string, read func() (models.EditPostInput, error)) error {
	if !validID(resourceID) {
		return Missing
	}
	in, err := read()
	if err != nil {
		return err
	}
	if err := a.screenText(in.Title, in.Body); err != nil {
		return err
	}
	if !bounded(in.Title, 0, 120) || !contentOK(in.Body, 4000) {
		return Bad("Check the post length.")
	}
	result, err := repositories.EditPost(ctx, a.DB, resourceID, actor.ID, strings.TrimSpace(in.Title), strings.TrimSpace(in.Body))
	if err != nil {
		return err
	}
	if result == 0 {
		return Missing
	}
	return nil
}

func (a *CommunityService) DeletePost(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	result, err := repositories.DeletePost(ctx, a.DB, resourceID, actor.ID)
	if err != nil {
		return err
	}
	if result == 0 {
		return Missing
	}
	return nil
}

func (a *CommunityService) visiblePostID(ctx context.Context, actor models.Identity, id string, writeAccess bool) error {
	if !validID(id) {
		return Missing
	}
	status, err := repositories.VisiblePostStatus(ctx, a.DB, actor.ID, id)
	if err != nil {
		return Missing
	}
	if writeAccess && status != "active" {
		return Bad("This community is archived and read-only.")
	}
	return nil
}

func (a *CommunityService) React(ctx context.Context, actor models.Identity, resourceID string) error {
	if err := a.visiblePostID(ctx, actor, resourceID, true); err != nil {
		return err
	}
	return repositories.AddReaction(ctx, a.DB, resourceID, actor.ID)
}

func (a *CommunityService) Unreact(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	return repositories.RemoveReaction(ctx, a.DB, resourceID, actor.ID)
}
