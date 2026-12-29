package services

import (
	"context"
	"encoding/json"
	"strings"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type OperationsService struct {
	*dependencies
}

func (a *dependencies) screenText(values ...string) error {
	for _, value := range values {
		if strings.ContainsRune(value, '\x00') {
			return Bad("Remove invalid characters.")
		}
		lower := strings.ToLower(value)
		for _, term := range a.Options.BlockedTerms {
			term = strings.ToLower(strings.TrimSpace(term))
			if term != "" && strings.Contains(lower, term) {
				return Bad("Please revise this text under the community rules. Contact support if this seems wrong.")
			}
		}
	}
	return nil
}

func (a *OperationsService) Overview(ctx context.Context, actor models.Identity) (json.RawMessage, error) {
	if err := a.staff(actor); err != nil {
		return nil, err
	}
	return repositories.Overview(ctx, a.DB)
}

func (a *OperationsService) ModerationActions(ctx context.Context, actor models.Identity) (*models.Page, error) {
	if err := a.moderator(ctx, actor); err != nil {
		return nil, err
	}
	return repositories.ModerationActions(ctx, a.DB, actor.ID, actor.Role)
}
