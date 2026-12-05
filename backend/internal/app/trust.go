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
	result, err := a.DB.Exec(r.Context(), `INSERT INTO blocks(actor_id,target_id) SELECT $1,id FROM users WHERE id=$2 ON CONFLICT DO NOTHING`, who(r).ID, id)
	if err != nil {
		return err
	}
	_ = result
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
		UserID   string `json:"user_id"`
		Category string `json:"category"`
		Details  string `json:"details"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !validID(in.UserID) || in.UserID == who(r).ID || !categoryOK(in.Category) || !bounded(in.Details, 1, 1000) {
		return bad("Choose a report reason and describe what happened.")
	}
	if err := a.limit(r, "reports:"+who(r).ID, 10, time.Hour); err != nil {
		return err
	}
	var id string
	err := a.DB.QueryRow(r.Context(), `INSERT INTO reports(reporter_id,target_user_id,category,details) SELECT $1,id,$3,$4 FROM users WHERE id=$2 RETURNING id`, who(r).ID, in.UserID, in.Category, strings.TrimSpace(in.Details)).Scan(&id)
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) stepUp(w http.ResponseWriter, r *http.Request) error {
	id := who(r)
	if id.Role == "member" {
		return forbidden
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
	if err := a.staff(r); err != nil {
		return err
	}
	return a.items(w, r, `SELECT jsonb_build_object('id',id,'target_user_id',target_user_id,'category',category,'details',details,'status',status,'assigned_to',assigned_to,'created_at',created_at) FROM reports ORDER BY (status='open') DESC,created_at DESC LIMIT 100`)
}
func (a *App) resolveReport(w http.ResponseWriter, r *http.Request) error {
	if err := a.staff(r); err != nil {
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
	if (in.Action != "reviewed" && in.Action != "suspend" && in.Action != "warn") || !bounded(in.Note, 1, 1000) {
		return bad("Choose an action and add a review note.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var target string
	if err = tx.QueryRow(r.Context(), `SELECT target_user_id FROM reports WHERE id=$1 FOR UPDATE`, r.PathValue("id")).Scan(&target); err != nil {
		return err
	}
	if in.Action == "suspend" {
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
