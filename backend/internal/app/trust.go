package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"github.com/pquerna/otp/totp"
	"net/http"
	"strings"
	"time"
)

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
func (a *App) trustRoutes() {
	a.route("GET /api/v1/me/blocks", true, true, func(w http.ResponseWriter, r *http.Request) error {
		return a.items(w, r, `SELECT jsonb_build_object('id',b.target_id,'display_name',p.display_name) FROM blocks b JOIN community_profiles p ON p.user_id=b.target_id WHERE b.actor_id=$1 ORDER BY b.created_at DESC LIMIT 100`, who(r).ID)
	})
	a.route("PUT /api/v1/me/blocks/{id}", true, true, a.block)
	a.route("DELETE /api/v1/me/blocks/{id}", true, true, a.unblock)
	a.route("POST /api/v1/reports", true, true, a.report)
	a.route("GET /api/v1/me/reports", true, true, func(w http.ResponseWriter, r *http.Request) error {
		return a.items(w, r, `SELECT jsonb_build_object('id',id,'category',category,'status',status,'created_at',created_at) FROM reports WHERE reporter_id=$1 ORDER BY created_at DESC LIMIT 100`, who(r).ID)
	})
	a.route("POST /api/v1/admin/step-up", true, true, a.stepUp)
	a.route("GET /api/v1/admin/reports", true, true, a.adminReports)
	a.route("PATCH /api/v1/admin/reports/{id}", true, true, a.resolveReport)
}
func (a *App) block(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if !validID(id) || id == who(r).ID {
		return bad("Choose another account.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	if err = lockPair(r, tx, id); err != nil {
		return err
	}
	result, err := tx.Exec(r.Context(), `INSERT INTO blocks(actor_id,target_id) SELECT $1,id FROM users WHERE id=$2 ON CONFLICT DO NOTHING`, who(r).ID, id)
	if err != nil {
		return err
	}
	_ = result
	if _, err = tx.Exec(r.Context(), `UPDATE matches SET status='ended',ended_at=COALESCE(ended_at,now()) WHERE user_low=LEAST($1::uuid,$2::uuid) AND user_high=GREATEST($1::uuid,$2::uuid)`, who(r).ID, id); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
func (a *App) unblock(w http.ResponseWriter, r *http.Request) error {
	if !validID(r.PathValue("id")) {
		return missing
	}
	_, err := a.DB.Exec(r.Context(), `DELETE FROM blocks WHERE actor_id=$1 AND target_id=$2`, who(r).ID, r.PathValue("id"))
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
func categoryOK(s string) bool {
	return s == "spam" || s == "harassment" || s == "inappropriate" || s == "privacy" || s == "other"
}
func (a *App) report(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		UserID    string `json:"user_id"`
		PostID    string `json:"post_id"`
		CommentID string `json:"comment_id"`
		MessageID string `json:"message_id"`
		Category  string `json:"category"`
		Details   string `json:"details"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	count := 0
	for _, v := range []string{in.UserID, in.PostID, in.CommentID, in.MessageID} {
		if v != "" {
			if !validID(v) {
				return bad("Invalid report target.")
			}
			count++
		}
	}
	if count != 1 || !categoryOK(in.Category) || !bounded(in.Details, 1, 1000) {
		return bad("Choose a report reason and describe what happened.")
	}
	if err := a.limit(r, "reports:"+who(r).ID, 10, time.Hour); err != nil {
		return err
	}
	var id string
	evidence := []byte(`{}`)
	if in.UserID != "" {
		if err := a.DB.QueryRow(r.Context(), `SELECT jsonb_build_object('display_name',display_name,'body',bio) FROM community_profiles WHERE user_id=$1`, in.UserID).Scan(&evidence); err != nil {
			return err
		}
		visible, err := a.canViewPhotos(r, in.UserID)
		if err != nil {
			return err
		}
		if visible {
			if err = a.DB.QueryRow(r.Context(), `SELECT jsonb_build_object('display_name',cp.display_name,'body',d.bio,'prompt',d.prompt,'intention',d.intention) FROM dating_profiles d JOIN community_profiles cp ON cp.user_id=d.user_id WHERE d.user_id=$1`, in.UserID).Scan(&evidence); err != nil {
				return err
			}
		}
	}
	if in.MessageID != "" {
		var matchID string
		if err := a.DB.QueryRow(r.Context(), `SELECT match_id,sender_id,jsonb_build_object('body',body) FROM messages WHERE id=$1`, in.MessageID).Scan(&matchID, &in.UserID, &evidence); err != nil {
			return err
		}
		if _, err := a.conversationAccess(r, matchID); err != nil {
			return err
		}
	}
	if in.PostID != "" {
		if err := a.visiblePostID(r, in.PostID, false); err != nil {
			return err
		}
		if err := a.DB.QueryRow(r.Context(), `SELECT author_id,jsonb_build_object('title',title,'body',body) FROM posts WHERE id=$1`, in.PostID).Scan(&in.UserID, &evidence); err != nil {
			return err
		}
	}
	if in.CommentID != "" {
		var postID string
		if err := a.DB.QueryRow(r.Context(), `SELECT co.post_id,co.author_id,jsonb_build_object('body',co.body) FROM comments co WHERE co.id=$2 AND co.status='active' AND NOT EXISTS(SELECT 1 FROM blocks b WHERE (b.actor_id=$1 AND b.target_id=co.author_id) OR (b.target_id=$1 AND b.actor_id=co.author_id))`, who(r).ID, in.CommentID).Scan(&postID, &in.UserID, &evidence); err != nil {
			return err
		}
		if err := a.visiblePostID(r, postID, false); err != nil {
			return err
		}
	}
	if in.UserID == who(r).ID {
		return bad("You cannot report yourself.")
	}
	err := a.DB.QueryRow(r.Context(), `INSERT INTO reports(reporter_id,target_user_id,category,details,post_id,comment_id,evidence,message_id) SELECT $1,id,$3,$4,NULLIF($5,'')::uuid,NULLIF($6,'')::uuid,$7::jsonb,NULLIF($8,'')::uuid FROM users WHERE id=$2 RETURNING id`, who(r).ID, in.UserID, in.Category, strings.TrimSpace(in.Details), in.PostID, in.CommentID, evidence, in.MessageID).Scan(&id)
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) stepUp(w http.ResponseWriter, r *http.Request) error {
	id := who(r)
	if id.Role == "member" {
		var scoped bool
		if err := a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM community_memberships WHERE user_id=$1 AND role='moderator')`, id.ID).Scan(&scoped); err != nil {
			return err
		}
		if !scoped {
			return forbidden
		}
	}
	if err := a.limit(r, "mfa:"+id.ID, 5, 5*time.Minute); err != nil {
		return err
	}
	var in struct {
		Code string `json:"code"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var encrypted []byte
	if err := a.DB.QueryRow(r.Context(), `SELECT admin_totp FROM users WHERE id=$1`, id.ID).Scan(&encrypted); err != nil {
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
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	result, err := tx.Exec(r.Context(), `INSERT INTO admin_totp_steps(user_id,step) VALUES($1,$2) ON CONFLICT DO NOTHING`, id.ID, matched)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return forbidden
	}
	if _, err = tx.Exec(r.Context(), `UPDATE sessions SET admin_until=now()+INTERVAL '10 minutes' WHERE id=$1`, id.SessionID); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	write(w, 200, map[string]bool{"verified": true})
	return nil
}
func (a *App) adminReports(w http.ResponseWriter, r *http.Request) error {
	if err := a.moderator(r); err != nil {
		return err
	}
	return a.items(w, r, `SELECT jsonb_build_object('id',r.id,'target_user_id',target_user_id,'post_id',post_id,'comment_id',comment_id,'message_id',message_id,'evidence',evidence,'category',category,'details',details,'status',status,'assigned_to',assigned_to,'created_at',created_at) FROM reports r WHERE `+reportScope+` ORDER BY (status='open') DESC,created_at DESC LIMIT 100`, who(r).ID, who(r).Role)
}
func (a *App) resolveReport(w http.ResponseWriter, r *http.Request) error {
	if err := a.moderator(r); err != nil {
		return err
	}
	if !validID(r.PathValue("id")) {
		return missing
	}
	var in struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if (in.Action != "reviewed" && in.Action != "suspend" && in.Action != "warn" && in.Action != "remove") || !bounded(in.Note, 1, 1000) {
		return bad("Choose an action and add a review note.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var target, postID, commentID, messageID string
	if err = tx.QueryRow(r.Context(), `SELECT target_user_id,COALESCE(post_id::text,''),COALESCE(comment_id::text,''),COALESCE(message_id::text,'') FROM reports r WHERE r.id=$3 AND `+reportScope+` FOR UPDATE`, who(r).ID, who(r).Role, r.PathValue("id")).Scan(&target, &postID, &commentID, &messageID); err != nil {
		return err
	}
	if in.Action == "suspend" {
		if who(r).Role == "member" {
			return forbidden
		}
		result, e := tx.Exec(r.Context(), `UPDATE users SET status='suspended' WHERE id=$1 AND role='member'`, target)
		if e != nil {
			return e
		}
		if result.RowsAffected() != 1 {
			return forbidden
		}
		if _, err = tx.Exec(r.Context(), `DELETE FROM sessions WHERE user_id=$1`, target); err != nil {
			return err
		}
	}
	if in.Action == "remove" {
		if postID == "" && commentID == "" && messageID == "" {
			return bad("This report has no removable content.")
		}
		if postID != "" {
			_, err = tx.Exec(r.Context(), `UPDATE posts SET status='removed',title='',body='',updated_at=now() WHERE id=$1`, postID)
		} else if commentID != "" {
			_, err = tx.Exec(r.Context(), `UPDATE comments SET status='removed',body='',updated_at=now() WHERE id=$1`, commentID)
		} else {
			_, err = tx.Exec(r.Context(), `UPDATE messages SET body='[Removed by moderator]' WHERE id=$1`, messageID)
		}
		if err != nil {
			return err
		}
	}
	if in.Action == "warn" {
		_, err = tx.Exec(r.Context(), `INSERT INTO notifications(user_id,kind,dedupe_key) VALUES($1,'warning',$2) ON CONFLICT DO NOTHING`, target, "warning:"+r.PathValue("id"))
		if err != nil {
			return err
		}
	}
	status := "reviewed"
	if in.Action != "reviewed" {
		status = "actioned"
	}
	if _, err = tx.Exec(r.Context(), `UPDATE reports SET status=$2,resolution=$3,assigned_to=$4 WHERE id=$1`, r.PathValue("id"), status, in.Note, who(r).ID); err != nil {
		return err
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO moderation_actions(actor_id,report_id,action,note) VALUES($1,$2,$3,$4)`, who(r).ID, r.PathValue("id"), in.Action, in.Note); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
