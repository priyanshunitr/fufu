package services

import (
	"context"
	"crypto/hmac"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"fufu/backend/internal/models"
	"fufu/backend/internal/password"
	"fufu/backend/internal/repositories"
)

type LifecycleService struct {
	*dependencies
}

func (a *LifecycleService) MySupport(ctx context.Context, actor models.Identity) (*models.Page, error) {
	return repositories.MySupport(ctx, a.DB, actor.ID)
}

func (a *LifecycleService) AdminSupport(ctx context.Context, actor models.Identity) (*models.Page, error) {
	if err := a.staff(actor); err != nil {
		return nil, err
	}
	return repositories.AdminSupport(ctx, a.DB)
}

func (a *LifecycleService) DeleteAccount(ctx context.Context, actor models.Identity, in models.DeleteAccountInput) error {
	if in.Confirmation != "DELETE" {
		return Bad("Type DELETE to confirm.")
	}
	if err := a.limit(ctx, "delete:"+actor.ID, 5, 10*time.Minute); err != nil {
		return err
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var email string
	// Lock challenge before user, matching verification's lock order.
	if email, err = repositories.AccountEmail(ctx, tx, actor.ID); err != nil {
		return err
	}
	if a.Options.PasswordSignIn {
		var hash string
		if hash, err = repositories.DeletionPassword(ctx, tx, actor.ID); err != nil {
			return err
		}
		ok, err := password.Verify(ctx, hash, in.Password)
		if err != nil {
			return err
		}
		if !ok {
			return Bad("Current password is incorrect.")
		}
	} else {
		if len(in.Code) != 6 {
			return Bad("Enter your fresh email code.")
		}
		var stored []byte
		stored, err = repositories.AttemptDeletionChallenge(ctx, tx, email)
		if err == pgx.ErrNoRows {
			return Bad("Request a fresh email code first.")
		}
		if err != nil {
			return err
		}
		if !hmac.Equal(stored, a.codeHash(email, in.Code)) {
			if err = tx.Commit(ctx); err != nil {
				return err
			}
			return Bad("The email code is invalid.")
		}
	}
	if err = repositories.MarkDeleting(ctx, tx, actor.ID); err != nil {
		return err
	}
	if err := repositories.ScheduleDeletion(ctx, tx, actor.ID); err != nil {
		return err
	}
	if err = repositories.InvalidateChallenges(ctx, tx, email); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func (a *LifecycleService) SupportTicket(ctx context.Context, actor models.Identity, in models.SupportInput) (string, error) {
	if !contentOK(in.Body, 2000) || (in.Category != "help" && in.Category != "appeal" && in.Category != "feedback") {
		return "", Bad("Choose a category and describe your request.")
	}
	if err := a.limit(ctx, "support:"+actor.ID, 5, 24*time.Hour); err != nil {
		return "", err
	}
	id, err := repositories.CreateTicket(ctx, a.DB, actor.ID, in.Category, strings.TrimSpace(in.Body))
	if err != nil {
		return "", err
	}
	return id, nil
}

func (a *LifecycleService) Appeal(ctx context.Context, ip string, read func() (models.SupportInput, error)) error {
	if err := a.limit(ctx, "appeal:"+ip, 3, time.Hour); err != nil {
		return err
	}
	in, err := read()
	if err != nil {
		return err
	}
	email, err := emailAddress(in.Email)
	if err != nil {
		return err
	}
	if !contentOK(in.Body, 2000) {
		return Bad("Describe your appeal in up to 2,000 characters.")
	}
	// A public appeal is unverified; it never changes an account or reveals whether it exists.
	return repositories.CreateAppeal(ctx, a.DB, email, strings.TrimSpace(in.Body))
}

func (a *LifecycleService) ResolveSupport(ctx context.Context, actor models.Identity, resourceID string, read func() (models.ResolveSupportInput, error)) error {
	if err := a.staff(actor); err != nil {
		return err
	}
	if !validID(resourceID) {
		return Missing
	}
	in, err := read()
	if err != nil {
		return err
	}
	if !bounded(in.Response, 1, 2000) {
		return Bad("Add a response.")
	}
	if in.RestoreAccount && actor.Role != "admin" {
		return forbidden
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	email, err := repositories.ResolveTicket(ctx, tx, resourceID, in.Response)
	if err != nil {
		return err
	}
	if in.RestoreAccount {
		if err = repositories.RestoreAccount(ctx, tx, email); err != nil {
			return err
		}
	}
	action := "support-resolved"
	if in.RestoreAccount {
		action = "support-account-restored"
	}
	if err = repositories.LogResolution(ctx, tx, actor.ID, action, resourceID+": "+in.Response); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
