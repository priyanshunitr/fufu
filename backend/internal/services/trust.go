package services

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"

	"fufu/backend/internal/models"
	"fufu/backend/internal/repositories"
)

type TrustService struct {
	*dependencies
	chat      *ChatService
	community *CommunityService
	media     *MediaService
}

func EncryptSecret(key, plain string) ([]byte, error) {
	sum := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, []byte(plain), nil), nil
}

func decryptSecret(key string, encrypted []byte) (string, error) {
	sum := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(encrypted) < gcm.NonceSize() {
		return "", forbidden
	}
	plain, err := gcm.Open(nil, encrypted[:gcm.NonceSize()], encrypted[gcm.NonceSize():], nil)
	return string(plain), err
}

func (a *TrustService) Blocks(ctx context.Context, actor models.Identity) (*models.Page, error) {
	return repositories.Blocks(ctx, a.DB, actor.ID)
}

func (a *TrustService) Reports(ctx context.Context, actor models.Identity) (*models.Page, error) {
	return repositories.Reports(ctx, a.DB, actor.ID)
}

func (a *TrustService) Block(ctx context.Context, actor models.Identity, id string) error {
	if !validID(id) || id == actor.ID {
		return Bad("Choose another account.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = repositories.LockPair(ctx, tx, actor.ID, id); err != nil {
		return err
	}
	if err = repositories.Block(ctx, tx, actor.ID, id); err != nil {
		return err
	}
	if err = repositories.EndBlockedMatches(ctx, tx, actor.ID, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (a *TrustService) Unblock(ctx context.Context, actor models.Identity, resourceID string) error {
	if !validID(resourceID) {
		return Missing
	}
	return repositories.Unblock(ctx, a.DB, actor.ID, resourceID)
}

func categoryOK(s string) bool {
	return s == "spam" || s == "harassment" || s == "inappropriate" || s == "privacy" || s == "other"
}

func (a *TrustService) Report(ctx context.Context, actor models.Identity, in models.ReportInput) (string, error) {
	count := 0
	for _, v := range []string{in.UserID, in.PostID, in.CommentID, in.MessageID} {
		if v != "" {
			if !validID(v) {
				return "", Bad("Invalid report target.")
			}
			count++
		}
	}
	if count != 1 || !categoryOK(in.Category) || !bounded(in.Details, 1, 1000) {
		return "", Bad("Choose a report reason and describe what happened.")
	}
	if err := a.limit(ctx, "reports:"+actor.ID, 10, time.Hour); err != nil {
		return "", err
	}
	var id string
	evidence := []byte(`{}`)
	if in.UserID != "" {
		var err error
		evidence, err = repositories.CommunityEvidence(ctx, a.DB, in.UserID)
		if err != nil {
			return "", err
		}
		visible, err := a.media.canViewPhotos(ctx, actor, in.UserID)
		if err != nil {
			return "", err
		}
		if visible {
			if evidence, err = repositories.DatingEvidence(ctx, a.DB, in.UserID); err != nil {
				return "", err
			}
		}
	}
	if in.MessageID != "" {
		var matchID string
		var err error
		matchID, in.UserID, evidence, err = repositories.MessageEvidence(ctx, a.DB, in.MessageID)
		if err != nil {
			return "", err
		}
		if _, err := a.chat.conversationAccess(ctx, actor, matchID); err != nil {
			return "", err
		}
	}
	if in.PostID != "" {
		if err := a.community.visiblePostID(ctx, actor, in.PostID, false); err != nil {
			return "", err
		}
		var err error
		in.UserID, evidence, err = repositories.PostEvidence(ctx, a.DB, in.PostID)
		if err != nil {
			return "", err
		}
	}
	if in.CommentID != "" {
		var postID string
		var err error
		postID, in.UserID, evidence, err = repositories.CommentEvidence(ctx, a.DB, actor.ID, in.CommentID)
		if err != nil {
			return "", err
		}
		if err := a.community.visiblePostID(ctx, actor, postID, false); err != nil {
			return "", err
		}
	}
	if in.UserID == actor.ID {
		return "", Bad("You cannot report yourself.")
	}
	id, err := repositories.CreateReport(ctx, a.DB, actor.ID, in.UserID, in.Category, strings.TrimSpace(in.Details), in.PostID, in.CommentID, evidence, in.MessageID)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (a *TrustService) StepUp(ctx context.Context, actor models.Identity, read func() (models.StepUpInput, error)) error {
	if actor.Role == "member" {
		scoped, err := repositories.IsCommunityModerator(ctx, a.DB, actor.ID)
		if err != nil {
			return err
		}
		if !scoped {
			return forbidden
		}
	}
	if err := a.limit(ctx, "mfa:"+actor.ID, 5, 5*time.Minute); err != nil {
		return err
	}
	in, err := read()
	if err != nil {
		return err
	}
	encrypted, err := repositories.AuthenticatorSecret(ctx, a.DB, actor.ID)
	if err != nil {
		return err
	}
	secret, err := decryptSecret(a.Options.Secret, encrypted)
	if err != nil {
		return forbidden
	}
	step := time.Now().Unix() / 30
	matched := int64(-1)
	for offset := int64(-1); offset <= 1; offset++ {
		expected, err := totp.GenerateCode(secret, time.Unix((step+offset)*30, 0))
		if err == nil && expected == in.Code {
			matched = step + offset
			break
		}
	}
	if matched < 0 {
		return forbidden
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	result, err := repositories.RecordAuthenticatorStep(ctx, tx, actor.ID, matched)
	if err != nil {
		return err
	}
	if result != 1 {
		return forbidden
	}
	if err = repositories.ElevateSession(ctx, tx, actor.SessionID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (a *TrustService) AdminReports(ctx context.Context, actor models.Identity) (*models.Page, error) {
	if err := a.moderator(ctx, actor); err != nil {
		return nil, err
	}
	return repositories.AdminReports(ctx, a.DB, actor.ID, actor.Role)
}

func (a *TrustService) ResolveReport(ctx context.Context, actor models.Identity, resourceID string, read func() (models.ResolveReportInput, error)) error {
	if err := a.moderator(ctx, actor); err != nil {
		return err
	}
	if !validID(resourceID) {
		return Missing
	}
	in, err := read()
	if err != nil {
		return err
	}
	if (in.Action != "reviewed" && in.Action != "suspend" && in.Action != "warn" && in.Action != "remove") || !bounded(in.Note, 1, 1000) {
		return Bad("Choose an action and add a review note.")
	}
	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	target, postID, commentID, messageID, err := repositories.LockReport(ctx, tx, actor.ID, actor.Role, resourceID)
	if err != nil {
		return err
	}
	if in.Action == "suspend" {
		if actor.Role == "member" {
			return forbidden
		}
		result, e := repositories.SuspendMember(ctx, tx, target)
		if e != nil {
			return e
		}
		if result != 1 {
			return forbidden
		}
		if err = repositories.RevokeAllSessions(ctx, tx, target); err != nil {
			return err
		}
	}
	if in.Action == "remove" {
		if postID == "" && commentID == "" && messageID == "" {
			return Bad("This report has no removable content.")
		}
		if postID != "" {
			err = repositories.RemovePost(ctx, tx, postID)
		} else if commentID != "" {
			err = repositories.RemoveComment(ctx, tx, commentID)
		} else {
			err = repositories.RemoveMessage(ctx, tx, messageID)
		}
		if err != nil {
			return err
		}
	}
	if in.Action == "warn" {
		err = repositories.WarnUser(ctx, tx, target, "warning:"+resourceID)
		if err != nil {
			return err
		}
	}
	status := "reviewed"
	if in.Action != "reviewed" {
		status = "actioned"
	}
	if err = repositories.ResolveReport(ctx, tx, resourceID, status, in.Note, actor.ID); err != nil {
		return err
	}
	if err = repositories.LogReportAction(ctx, tx, actor.ID, resourceID, in.Action, in.Note); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
