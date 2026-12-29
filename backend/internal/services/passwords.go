package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"fufu/backend/internal/models"
	"fufu/backend/internal/password"
	"fufu/backend/internal/repositories"
)

type PasswordService struct {
	*dependencies
	account *AccountService
}

func validatePasswordInput(in models.PasswordInput) (models.PasswordInput, error) {
	email, err := emailAddress(in.Email)
	if err != nil {
		return in, err
	}
	in.Email = email
	if in.Client != "web" && in.Client != "native" {
		return in, Bad("Choose a supported client.")
	}
	if len(in.Password) > 512 {
		return in, Bad("Password is too long.")
	}
	return in, nil
}

func (a *PasswordService) RegisterPassword(ctx context.Context, ip string, userAgent string, read func() (models.PasswordInput, error)) (*models.Session, error) {
	if err := a.limit(ctx, fmt.Sprintf("register-ip:%x", a.codeHash("ip", ip)), 10, time.Hour); err != nil {
		return nil, err
	}
	in, err := read()
	if err != nil {
		return nil, err
	}
	in, err = validatePasswordInput(in)
	if err != nil {
		return nil, err
	}
	if !password.Valid(in.Password) {
		return nil, Bad("Choose a password with 6 to 128 characters.")
	}
	hash, err := password.Hash(ctx, in.Password)
	if err != nil {
		return nil, err
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	result, err := repositories.RegisterUser(ctx, tx, in.Email, hash)
	if err != nil {
		return nil, err
	}
	if result == 0 {
		return nil, Failure{409, "account_exists", "An account already uses this email. Sign in or contact support."}
	}
	return a.account.createSession(ctx, tx, userAgent, in.Email, in.Client)
}

func (a *PasswordService) PasswordSignIn(ctx context.Context, ip string, userAgent string, read func() (models.PasswordInput, error)) (*models.Session, error) {
	if err := a.limit(ctx, fmt.Sprintf("password-ip:%x", a.codeHash("ip", ip)), 30, 10*time.Minute); err != nil {
		return nil, err
	}
	in, err := read()
	if err != nil {
		return nil, err
	}
	in, err = validatePasswordInput(in)
	if err != nil {
		return nil, err
	}
	if err = a.limit(ctx, fmt.Sprintf("password-email:%x", a.codeHash("email", in.Email)), 10, 10*time.Minute); err != nil {
		return nil, err
	}
	hash, err := repositories.LoginHash(ctx, a.DB, in.Email)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}
	valid, err := password.Verify(ctx, hash, in.Password)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, Failure{401, "invalid_credentials", "Email or password is incorrect."}
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	// Serialize against password changes. An old password must not create a new session after revocation.
	current, err := repositories.LockLoginHash(ctx, tx, in.Email)
	if err != nil {
		return nil, err
	}
	if current != hash {
		return nil, Failure{401, "invalid_credentials", "Email or password is incorrect."}
	}
	return a.account.createSession(ctx, tx, userAgent, in.Email, in.Client)
}

func (a *PasswordService) ChangePassword(ctx context.Context, actor models.Identity, read func() (models.ChangePasswordInput, error)) error {
	if err := a.limit(ctx, "password-change:"+actor.ID, 5, 10*time.Minute); err != nil {
		return err
	}
	in, err := read()
	if err != nil {
		return err
	}
	if !password.Valid(in.New) {
		return Bad("Choose a password with 6 to 128 characters.")
	}
	old, err := repositories.PasswordHash(ctx, a.DB, actor.ID)
	if err != nil {
		return err
	}
	ok, err := password.Verify(ctx, old, in.Current)
	if err != nil {
		return err
	}
	if !ok {
		return Failure{400, "invalid_credentials", "Current password is incorrect."}
	}
	hash, err := password.Hash(ctx, in.New)
	if err != nil {
		return err
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	result, err := repositories.ChangePassword(ctx, tx, hash, actor.ID, old)
	if err != nil {
		return err
	}
	if result != 1 {
		return Bad("Your password changed. Please try again.")
	}
	if err = repositories.RevokeOtherSessions(ctx, tx, actor.ID, actor.SessionID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
