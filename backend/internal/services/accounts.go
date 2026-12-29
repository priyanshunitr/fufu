package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type AccountService struct {
	*dependencies
}

func (a *dependencies) codeHash(email, code string) []byte {
	h := hmac.New(sha256.New, []byte(a.Options.Secret))
	h.Write([]byte(email + ":" + code))
	return h.Sum(nil)
}

func (a *AccountService) AuthMode() string {
	mode := "email_code"
	if a.Options.LocalSignIn {
		mode = "local"
	}
	if a.Options.PasswordSignIn {
		mode = "password"
	}
	return mode
}

func (a *AccountService) Interests(ctx context.Context) (*models.Page, error) {
	return repositories.Interests(ctx, a.DB)
}

func emailAddress(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	v, err := mail.ParseAddress(s)
	if err != nil || v.Address != s || len(s) > 254 || !strings.Contains(s, ".") {
		return "", Bad("Enter a valid email address.")
	}
	return s, nil
}

func (a *AccountService) RequestCode(ctx context.Context, ip string, read func() (models.RequestCodeInput, error)) error {
	if err := a.limit(ctx, fmt.Sprintf("auth-ip:%x", a.codeHash("ip", ip)), 10, 10*time.Minute); err != nil {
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
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	result, err := repositories.StartChallenge(ctx, a.DB, email, a.codeHash(email, code))
	if err != nil {
		return err
	}
	if result > 0 {
		if err = a.Options.Mailer.SendCode(ctx, email, code); err != nil {
			_ = repositories.DiscardChallenge(ctx, a.DB, email, a.codeHash(email, code))
			return Failure{503, "email_unavailable", "Email delivery is unavailable. Please try again shortly."}
		}
	}
	return nil
}

func (a *AccountService) VerifyCode(ctx context.Context, ip string, userAgent string, read func() (models.VerifyCodeInput, error)) (*models.Session, error) {
	if err := a.limit(ctx, fmt.Sprintf("verify-ip:%x", a.codeHash("ip", ip)), 30, 10*time.Minute); err != nil {
		return nil, err
	}
	in, err := read()
	if err != nil {
		return nil, err
	}
	email, err := emailAddress(in.Email)
	if err != nil {
		return nil, err
	}
	if len(in.Code) != 6 || (in.Client != "web" && in.Client != "native") {
		return nil, Bad("Enter the six-digit code and a supported client.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	stored, _, err := repositories.AttemptChallenge(ctx, tx, email)
	invalid := Failure{400, "invalid_code", "The code is invalid or expired. Request another code."}
	if err == pgx.ErrNoRows {
		return nil, invalid
	}
	if err != nil {
		return nil, err
	}
	if !hmac.Equal(stored, a.codeHash(email, in.Code)) {
		if err = tx.Commit(ctx); err != nil {
			return nil, err
		}
		return nil, invalid
	}
	if err = repositories.ConsumeChallenge(ctx, tx, email); err != nil {
		return nil, err
	}
	return a.createSession(ctx, tx, userAgent, email, in.Client)
}

// Local sign-in is registered only in development. It never sends email or
// pretends to verify ownership, and staging/production retain the OTP flow.
func (a *AccountService) LocalSignIn(ctx context.Context, ip string, userAgent string, read func() (models.LocalSignInInput, error)) (*models.Session, error) {
	if !a.Options.LocalSignIn {
		return nil, Missing
	}
	if err := a.limit(ctx, fmt.Sprintf("local-sign-in:%x", a.codeHash("ip", ip)), 30, 10*time.Minute); err != nil {
		return nil, err
	}
	in, err := read()
	if err != nil {
		return nil, err
	}
	email, err := emailAddress(in.Email)
	if err != nil {
		return nil, err
	}
	if in.Client != "web" && in.Client != "native" {
		return nil, Bad("Choose a supported client.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	return a.createSession(ctx, tx, userAgent, email, in.Client)
}

func (a *AccountService) createSession(ctx context.Context, tx pgx.Tx, label, email, client string) (*models.Session, error) {
	userID, status, err := repositories.EnsureUser(ctx, tx, email)
	if err != nil {
		return nil, err
	}
	if status != "active" {
		return nil, Failure{403, "account_unavailable", "This account is unavailable. Contact support."}
	}
	if err = repositories.EnsureProfile(ctx, tx, userID); err != nil {
		return nil, err
	}
	raw, csrf := token(), token()

	if len(label) > 200 {
		label = label[:200]
	}
	if err = repositories.CreateSession(ctx, tx, digest(raw), userID, csrf, label); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &models.Session{Token: raw, CSRF: csrf, Client: client}, nil
}

func (a *AccountService) Me(ctx context.Context, actor models.Identity) (json.RawMessage, error) {
	return repositories.CurrentUser(ctx, a.DB, actor.ID, actor.CSRF)
}

func (a *AccountService) Onboard(ctx context.Context, actor models.Identity, in models.OnboardInput) (json.RawMessage, error) {
	birth, err := time.Parse("2006-01-02", in.BirthDate)
	if err != nil || birth.After(time.Now().UTC().AddDate(-18, 0, 0)) || birth.Before(time.Now().UTC().AddDate(-120, 0, 0)) {
		return nil, Bad("You must be at least 18. Enter your birthday as YYYY-MM-DD.")
	}
	if !bounded(in.DisplayName, 2, 50) || !in.AcceptRules {
		return nil, Bad("Enter a name and accept the community rules.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	result, err := repositories.SetBirthDate(ctx, tx, actor.ID, birth)
	if err != nil {
		return nil, err
	}
	if result == 0 {
		return nil, Bad("Onboarding is already complete. Contact support to correct your birthday.")
	}
	if err = repositories.SetDisplayName(ctx, tx, actor.ID, strings.TrimSpace(in.DisplayName)); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return a.Me(ctx, actor)
}

func (a *AccountService) UpdateCommunityProfile(ctx context.Context, actor models.Identity, in models.UpdateCommunityProfileInput) (json.RawMessage, error) {
	if err := a.screenText(in.DisplayName, in.Bio); err != nil {
		return nil, err
	}
	if !bounded(in.DisplayName, 2, 50) || !bounded(in.Bio, 0, 500) || len(in.Interests) > 10 {
		return nil, Bad("Check your name, bio, and interests.")
	}
	if in.Interests == nil {
		in.Interests = []string{}
	}
	seen := map[string]bool{}
	for _, v := range in.Interests {
		if seen[v] {
			return nil, Bad("Choose each interest once.")
		}
		seen[v] = true
	}
	count, err := repositories.CountInterests(ctx, a.DB, in.Interests)
	if err != nil {
		return nil, err
	}
	if count != len(in.Interests) {
		return nil, Bad("Choose interests from the available list.")
	}
	err = repositories.UpdateProfile(ctx, a.DB, actor.ID, strings.TrimSpace(in.DisplayName), strings.TrimSpace(in.Bio), in.Interests)
	if err != nil {
		return nil, err
	}
	return a.Me(ctx, actor)
}

func (a *AccountService) Logout(ctx context.Context, actor models.Identity) error {
	return repositories.DeleteSession(ctx, a.DB, actor.SessionID)
}

func (a *AccountService) Sessions(ctx context.Context, actor models.Identity) (*models.Page, error) {
	return repositories.Sessions(ctx, a.DB, actor.ID, actor.SessionID)
}

func (a *AccountService) RevokeSession(ctx context.Context, actor models.Identity, id string) error {
	if !validID(id) {
		return Missing
	}
	return repositories.RevokeSession(ctx, a.DB, id, actor.ID)
}
