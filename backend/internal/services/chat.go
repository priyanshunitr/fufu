package services

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type ChatService struct {
	*dependencies
}

func (a *ChatService) GetNotificationPreferences(ctx context.Context, actor models.Identity) (json.RawMessage, error) {
	return repositories.NotificationPreferences(ctx, a.DB, actor.ID)
}

func (a *ChatService) MatchDetail(ctx context.Context, actor models.Identity, resourceID string) (json.RawMessage, error) {
	if !validID(resourceID) {
		return nil, Missing
	}
	return repositories.Match(ctx, a.DB, actor.ID, resourceID)
}

func (a *ChatService) conversationAccess(ctx context.Context, actor models.Identity, id string) (string, error) {
	if !validID(id) {
		return "", Missing
	}
	return repositories.ConversationStatus(ctx, a.DB, actor.ID, id)
}

func (a *ChatService) Messages(ctx context.Context, actor models.Identity, resourceID string, rawCursor string) (*models.Page, error) {
	if _, err := a.conversationAccess(ctx, actor, resourceID); err != nil {
		return nil, err
	}
	t, id, err := cursor(rawCursor)
	if err != nil {
		return nil, err
	}
	return repositories.Messages(ctx, a.DB, actor.ID, resourceID, t, id)
}

func (a *ChatService) SendMessage(ctx context.Context, actor models.Identity, resourceID string, read func() (models.SendMessageInput, error)) (string, error) {
	if !validID(resourceID) {
		return "", Missing
	}
	in, err := read()
	if err != nil {
		return "", err
	}
	if err := a.screenText(in.Body); err != nil {
		return "", err
	}
	if !contentOK(in.Body, 2000) || !validID(in.ClientID) {
		return "", Bad("Send a message of 1–2,000 characters and a valid request ID.")
	}
	if err := a.limit(ctx, "messages:"+actor.ID, 60, time.Minute); err != nil {
		return "", err
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	other, err := repositories.OtherParticipant(ctx, tx, actor.ID, resourceID)
	if err != nil {
		return "", err
	}
	if err = repositories.LockPair(ctx, tx, actor.ID, other); err != nil {
		return "", err
	}
	// Recheck after taking the same participant locks used by block and unmatch.
	status, err := repositories.WritableConversation(ctx, tx, actor.ID, resourceID, actor.SessionID)
	if err != nil {
		return "", err
	}
	if status != "active" {
		return "", Bad("This conversation has ended and is read-only.")
	}
	id, err := repositories.InsertMessage(ctx, tx, resourceID, actor.ID, in.ClientID, strings.TrimSpace(in.Body))
	if err != nil {
		return "", err
	}
	err = repositories.NotifyMessage(ctx, tx, other, actor.ID, resourceID, id)
	if err != nil {
		return "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return id, nil
}

func (a *ChatService) ReadMessages(ctx context.Context, actor models.Identity, resourceID string, read func() (models.ReadMessagesInput, error)) error {
	if _, err := a.conversationAccess(ctx, actor, resourceID); err != nil {
		return err
	}
	in, err := read()
	if err != nil {
		return err
	}
	if !validID(in.MessageID) {
		return Bad("Choose a visible message.")
	}
	result, err := repositories.MarkRead(ctx, a.DB, actor.ID, in.MessageID, resourceID)
	if err != nil {
		return err
	}
	if result != 1 {
		return Missing
	}
	return nil
}

func (a *ChatService) HideConversation(ctx context.Context, actor models.Identity, resourceID string) error {
	status, err := a.conversationAccess(ctx, actor, resourceID)
	if err != nil {
		return err
	}
	if status != "ended" {
		return Bad("Unmatch before removing a conversation from your inbox.")
	}
	return repositories.HideConversation(ctx, a.DB, resourceID, actor.ID)
}

func (a *ChatService) NotificationPreferences(ctx context.Context, actor models.Identity, in models.NotificationPreferencesInput) error {
	return repositories.SaveNotificationPreferences(ctx, a.DB, actor.ID, in.Community, in.Dating)
}
