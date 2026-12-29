package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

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

func (a *ChatService) SendMessage(ctx context.Context, actor models.Identity, resourceID string, introduction bool, read func() (models.SendMessageInput, error)) (*models.SentMessage, error) {
	if !validID(resourceID) || (introduction && actor.ID == resourceID) {
		return nil, Missing
	}
	in, err := read()
	if err != nil {
		return nil, err
	}
	if err := a.screenText(in.Body); err != nil {
		return nil, err
	}
	if !contentOK(in.Body, 2000) || !validID(in.ClientID) {
		return nil, Bad("Send a message of 1–2,000 characters and a valid request ID.")
	}
	if err := a.limit(ctx, "messages:"+actor.ID, 60, time.Minute); err != nil {
		return nil, err
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	other := resourceID
	if !introduction {
		other, err = repositories.OtherParticipant(ctx, tx, actor.ID, resourceID)
		if err != nil {
			return nil, err
		}
	}
	if err = repositories.LockPair(ctx, tx, actor.ID, other); err != nil {
		return nil, err
	}
	if introduction {
		resourceID, err = repositories.Introduction(ctx, tx, actor.ID, other)
		if err != nil {
			return nil, err
		}
	}
	// Recheck after taking the same participant locks used by block and unmatch.
	phase, err := repositories.WritableConversation(ctx, tx, actor.ID, resourceID, actor.SessionID)
	if err != nil {
		return nil, err
	}
	if phase == "ended" {
		return nil, Bad("This conversation has ended and is read-only.")
	}
	if phase == "waiting" {
		id, err := repositories.PreviousMessage(ctx, tx, resourceID, actor.ID, in.ClientID, strings.TrimSpace(in.Body))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, Bad("Wait for a reply or a like back before sending another message.")
		}
		if err != nil {
			return nil, err
		}
		return &models.SentMessage{ID: id, MatchID: resourceID}, nil
	}
	id, err := repositories.InsertMessage(ctx, tx, resourceID, actor.ID, in.ClientID, strings.TrimSpace(in.Body))
	if err != nil {
		return nil, err
	}
	err = repositories.NotifyMessage(ctx, tx, other, actor.ID, resourceID, id)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &models.SentMessage{ID: id, MatchID: resourceID}, nil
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
