package app

import (
	"crypto/hmac"
	"fufu/backend/internal/password"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
	"time"
)

func (a *App) lifecycleRoutes() {
	a.route("DELETE /api/v1/me", true, false, a.deleteAccount)
	a.route("POST /api/v1/support/tickets", true, false, a.supportTicket)
	a.route("POST /api/v1/support/appeals", false, false, a.appeal)
	a.route("GET /api/v1/me/support", true, false, func(w http.ResponseWriter, r *http.Request) error {
		return a.items(w, r, `SELECT jsonb_build_object('id',id,'category',category,'body',body,'status',status,'response',response,'created_at',created_at) FROM support_tickets WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`, who(r).ID)
	})
	a.route("GET /api/v1/admin/support", true, true, func(w http.ResponseWriter, r *http.Request) error {
		if err := a.staff(r); err != nil {
			return err
		}
		return a.items(w, r, `SELECT jsonb_build_object('id',id,'user_id',user_id,'email',email,'category',category,'body',body,'status',status,'response',response,'created_at',created_at) FROM support_tickets ORDER BY (status='open') DESC,created_at DESC LIMIT 100`)
	})
	a.route("PATCH /api/v1/admin/support/{id}", true, true, a.resolveSupport)
}
func (a *App) deleteAccount(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Code         string `json:"code"`
		Password     string `json:"password"`
		Confirmation string `json:"confirmation"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if in.Confirmation != "DELETE" {
		return bad("Type DELETE to confirm.")
	}
	if err := a.limit(r, "delete:"+who(r).ID, 5, 10*time.Minute); err != nil {
		return err
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var email string
	// Lock challenge before user, matching verification's lock order.
	if err = tx.QueryRow(r.Context(), `SELECT email FROM users WHERE id=$1`, who(r).ID).Scan(&email); err != nil {
		return err
	}
	if a.Options.PasswordSignIn {
		var hash string
		if err = tx.QueryRow(r.Context(), `SELECT COALESCE(password_hash,'') FROM users WHERE id=$1 FOR UPDATE`, who(r).ID).Scan(&hash); err != nil {
			return err
		}
		ok, err := password.Verify(r.Context(), hash, in.Password)
		if err != nil {
			return err
		}
		if !ok {
			return bad("Current password is incorrect.")
		}
	} else {
		if len(in.Code) != 6 {
			return bad("Enter your fresh email code.")
		}
		var stored []byte
		err = tx.QueryRow(r.Context(), `UPDATE verification_challenges SET attempts=attempts+1 WHERE email=$1 AND consumed=false AND attempts<5 AND expires_at>now() RETURNING digest`, email).Scan(&stored)
		if err == pgx.ErrNoRows {
			return bad("Request a fresh email code first.")
		}
		if err != nil {
			return err
		}
		if !hmac.Equal(stored, a.codeHash(email, in.Code)) {
			if err = tx.Commit(r.Context()); err != nil {
				return err
			}
			return bad("The email code is invalid.")
		}
	}
	if _, err = tx.Exec(r.Context(), `UPDATE users SET status='deleting' WHERE id=$1`, who(r).ID); err != nil {
		return err
	}
	for _, q := range []string{`DELETE FROM sessions WHERE user_id=$1`, `UPDATE dating_profiles SET discoverable=false WHERE user_id=$1`, `UPDATE matches SET status='ended',ended_at=COALESCE(ended_at,now()) WHERE user_low=$1 OR user_high=$1`, `INSERT INTO deletion_jobs(user_id) VALUES($1) ON CONFLICT DO NOTHING`} {
		if _, err = tx.Exec(r.Context(), q, who(r).ID); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(r.Context(), `UPDATE verification_challenges SET consumed=true WHERE email=$1`, email); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: "fufu_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.Options.SecureCookies, SameSite: http.SameSiteStrictMode})
	write(w, 202, map[string]string{"message": "Your account is hidden and signed out. Cleanup is queued."})
	return nil
}

type supportInput struct {
	Email    string `json:"email"`
	Category string `json:"category"`
	Body     string `json:"body"`
}

func (a *App) supportTicket(w http.ResponseWriter, r *http.Request) error {
	var in supportInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !contentOK(in.Body, 2000) || (in.Category != "help" && in.Category != "appeal" && in.Category != "feedback") {
		return bad("Choose a category and describe your request.")
	}
	if err := a.limit(r, "support:"+who(r).ID, 5, 24*time.Hour); err != nil {
		return err
	}
	var id string
	err := a.DB.QueryRow(r.Context(), `INSERT INTO support_tickets(user_id,email,category,body) SELECT id,email,$2,$3 FROM users WHERE id=$1 RETURNING id`, who(r).ID, in.Category, strings.TrimSpace(in.Body)).Scan(&id)
	if err != nil {
		return err
	}
	write(w, 201, map[string]string{"id": id})
	return nil
}
func (a *App) appeal(w http.ResponseWriter, r *http.Request) error {
	if err := a.limit(r, "appeal:"+remoteIP(r), 3, time.Hour); err != nil {
		return err
	}
	var in supportInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	email, err := emailAddress(in.Email)
	if err != nil {
		return err
	}
	if !contentOK(in.Body, 2000) {
		return bad("Describe your appeal in up to 2,000 characters.")
	}
	// A public appeal is unverified; it never changes an account or reveals whether it exists.
	_, err = a.DB.Exec(r.Context(), `INSERT INTO support_tickets(email,category,body) VALUES($1,'appeal',$2)`, email, strings.TrimSpace(in.Body))
	if err != nil {
		return err
	}
	write(w, 202, map[string]string{"message": "Appeal received for local review. This does not change account access."})
	return nil
}
func (a *App) resolveSupport(w http.ResponseWriter, r *http.Request) error {
	if err := a.staff(r); err != nil {
		return err
	}
	if !validID(r.PathValue("id")) {
		return missing
	}
	var in struct {
		Response       string `json:"response"`
		RestoreAccount bool   `json:"restore_account"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !bounded(in.Response, 1, 2000) {
		return bad("Add a response.")
	}
	if in.RestoreAccount && who(r).Role != "admin" {
		return forbidden
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var email string
	err = tx.QueryRow(r.Context(), `UPDATE support_tickets SET response=$2,status='resolved' WHERE id=$1 RETURNING email`, r.PathValue("id"), in.Response).Scan(&email)
	if err != nil {
		return err
	}
	if in.RestoreAccount {
		if _, err = tx.Exec(r.Context(), `UPDATE users SET status='active' WHERE email=$1 AND status='suspended' AND role='member'`, email); err != nil {
			return err
		}
	}
	action := "support-resolved"
	if in.RestoreAccount {
		action = "support-account-restored"
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO moderation_actions(actor_id,action,note) VALUES($1,$2,$3)`, who(r).ID, action, r.PathValue("id")+": "+in.Response); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
