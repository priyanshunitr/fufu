package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type SessionService struct {
	*dependencies
}

// Authenticate applies the session, CSRF and age checks in that order.
// A non-nil csrf value indicates a cookie-authenticated write.
func (a *SessionService) Authenticate(ctx context.Context, raw string, csrf *string, adult bool) (models.Identity, error) {
	if len(raw) < 32 || len(raw) > 128 {
		return models.Identity{}, Failure{401, "unauthorized", "Please sign in."}
	}
	id, err := repositories.SessionIdentity(ctx, a.DB, digest(raw))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Identity{}, Failure{401, "unauthorized", "Your session has ended. Please sign in."}
	}
	if err != nil {
		return models.Identity{}, err
	}
	if csrf != nil && *csrf != id.CSRF {
		return models.Identity{}, forbidden
	}
	if adult && !id.Adult {
		return models.Identity{}, Failure{403, "onboarding_required", "Complete your adult profile first."}
	}
	return id, nil
}

func (a *dependencies) limit(ctx context.Context, key string, max int, window time.Duration) error {
	key = fmt.Sprintf("%s:%d", key, time.Now().Unix()/int64(window.Seconds()))
	hits, err := repositories.CountRequest(ctx, a.DB, key, fmt.Sprintf("%d seconds", int(window.Seconds()*2)))
	if err != nil {
		return err
	}
	if hits > max {
		return Failure{429, "rate_limited", "Please wait before trying again."}
	}
	return nil
}

func (a *SessionService) LimitWrite(ctx context.Context, userID string) error {
	return a.limit(ctx, "write:"+userID, 120, time.Minute)
}

func (a *dependencies) staff(id models.Identity) error {
	if id.Role == "member" {
		return forbidden
	}
	if !id.Elevated {
		return Failure{403, "step_up_required", "Verify your authenticator code to open moderation."}
	}
	return nil
}
