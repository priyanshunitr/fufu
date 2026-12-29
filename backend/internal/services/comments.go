package services

import (
	"context"
	"strings"
	"time"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type CommentService struct {
	*dependencies
	community *CommunityService
}

func (a *CommentService) Comments(ctx context.Context, actor models.Identity, resourceID string, rawCursor string) (*models.Page, error) {
	if err := a.community.visiblePostID(ctx, actor, resourceID, false); err != nil {
		return nil, err
	}
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}
	return repositories.Comments(ctx, a.DB, actor.ID, resourceID, t, id)
}

func (a *CommentService) OwnComments(ctx context.Context, actor models.Identity, rawCursor string) (*models.Page, error) {
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}
	return repositories.OwnComments(ctx, a.DB, actor.ID, t, id)
}

func (a *CommentService) CreateComment(ctx context.Context, actor models.Identity, resourceID string, read func() (models.CreateCommentInput, error)) (string, error) {
	if err := a.community.visiblePostID(ctx, actor, resourceID, true); err != nil {
		return "", err
	}
	if err := a.limit(ctx, "comments:"+actor.ID, 60, time.Hour); err != nil {
		return "", err
	}
	in, err := read()
	if err != nil {
		return "", err
	}
	if err := a.screenText(in.Body); err != nil {
		return "", err
	}
	if !contentOK(in.Body, 1000) || !validID(in.ClientID) || (in.ParentID != "" && !validID(in.ParentID)) {
		return "", Bad("Check your reply and request ID.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var recipient string
	if in.ParentID != "" {
		recipient, err = repositories.ParentAuthor(ctx, tx, actor.ID, in.ParentID, resourceID)
	} else {
		recipient, err = repositories.PostAuthor(ctx, tx, resourceID)
	}
	if err != nil {
		return "", Bad("This reply target is no longer available.")
	}
	id, err := repositories.InsertComment(ctx, tx, resourceID, actor.ID, in.ParentID, strings.TrimSpace(in.Body), in.ClientID)
	if err != nil {
		return "", err
	}
	if recipient != actor.ID {
		err = repositories.NotifyReply(ctx, tx, recipient, actor.ID, resourceID, id)
		if err != nil {
			return "", err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return id, nil
}

func (a *CommentService) EditComment(ctx context.Context, actor models.Identity, resourceID string, read func() (models.EditCommentInput, error)) error {
	if !validID(resourceID) {
		return Missing
	}
	in, err := read()
	if err != nil {
		return err
	}
	if err := a.screenText(in.Body); err != nil {
		return err
	}
	if !contentOK(in.Body, 1000) {
		return Bad("A reply must be 1–1,000 characters.")
	}
	result, err := repositories.EditComment(ctx, a.DB, resourceID, actor.ID, strings.TrimSpace(in.Body))
	if err != nil {
		return err
	}
	if result != 1 {
		return Missing
	}
	return nil
}

func (a *CommentService) DeleteComment(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	result, err := repositories.DeleteComment(ctx, a.DB, resourceID, actor.ID)
	if err != nil {
		return err
	}
	if result != 1 {
		return Missing
	}
	return nil
}

func (a *CommentService) Notifications(ctx context.Context, actor models.Identity, rawCursor string) (*models.Page, error) {
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}
	return repositories.Notifications(ctx, a.DB, actor.ID, t, id)
}

func (a *CommentService) ReadNotification(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	return repositories.ReadNotification(ctx, a.DB, resourceID, actor.ID)
}
