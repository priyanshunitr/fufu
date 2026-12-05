package app

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"math/big"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (a *App) codeHash(email, code string) []byte {
	h := hmac.New(sha256.New, []byte(a.Options.Secret))
	h.Write([]byte(email + ":" + code))
	return h.Sum(nil)
}
func (a *App) accountsRoutes() {
	a.route("GET /api/v1/auth/options", false, false, func(w http.ResponseWriter, r *http.Request) error {
		mode := "email_code"
		if a.Options.LocalSignIn {
			mode = "local"
		}
		if a.Options.PasswordSignIn {
			mode = "password"
		}
		write(w, 200, map[string]any{"mode": mode, "email_code_required": mode == "email_code"})
		return nil
	})
	if a.Options.LocalSignIn && !a.Options.PasswordSignIn {
		a.route("POST /api/v1/auth/local-sign-in", false, false, a.localSignIn)
	}
	if a.Options.PasswordSignIn {
		a.route("POST /api/v1/auth/register", false, false, a.registerPassword)
		a.route("POST /api/v1/auth/password-sign-in", false, false, a.passwordSignIn)
		a.route("PUT /api/v1/me/password", true, false, a.changePassword)
	} else {
		a.route("POST /api/v1/auth/request-code", false, false, a.requestCode)
		a.route("POST /api/v1/auth/verify-code", false, false, a.verifyCode)
	}
	a.route("GET /api/v1/me", true, false, a.me)
	a.route("POST /api/v1/me/onboarding", true, false, a.onboard)
	a.route("PATCH /api/v1/me/community-profile", true, true, a.updateCommunityProfile)
	a.route("POST /api/v1/auth/logout", true, false, a.logout)
	a.route("GET /api/v1/me/sessions", true, false, a.sessions)
	a.route("DELETE /api/v1/me/sessions/{id}", true, false, a.revokeSession)
	a.route("GET /api/v1/interests", true, false, func(w http.ResponseWriter, r *http.Request) error {
		return a.items(w, r, `SELECT jsonb_build_object('id',id,'name',name) FROM interests ORDER BY name`)
	})
	a.trustRoutes()
	a.mediaRoutes()
}
func emailAddress(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	v, err := mail.ParseAddress(s)
	if err != nil || v.Address != s || len(s) > 254 || !strings.Contains(s, ".") {
		return "", bad("Enter a valid email address.")
	}
	return s, nil
}
func (a *App) requestCode(w http.ResponseWriter, r *http.Request) error {
	if err := a.limit(r, fmt.Sprintf("auth-ip:%x", a.codeHash("ip", remoteIP(r))), 10, 10*time.Minute); err != nil {
		return err
	}
	var in struct {
		Email string `json:"email"`
	}
	if err := decode(w, r, &in); err != nil {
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
	result, err := a.DB.Exec(r.Context(), `INSERT INTO verification_challenges(email,digest,expires_at) VALUES($1,$2,now()+INTERVAL '10 minutes') ON CONFLICT(email) DO UPDATE SET digest=excluded.digest,created_at=now(),expires_at=excluded.expires_at,attempts=0,consumed=false WHERE verification_challenges.created_at<now()-INTERVAL '60 seconds'`, email, a.codeHash(email, code))
	if err != nil {
		return err
	}
	if result.RowsAffected() > 0 {
		if err = a.Options.Mailer.SendCode(r.Context(), email, code); err != nil {
			_, _ = a.DB.Exec(r.Context(), `DELETE FROM verification_challenges WHERE email=$1 AND digest=$2`, email, a.codeHash(email, code))
			return failure{503, "email_unavailable", "Email delivery is unavailable. Please try again shortly."}
		}
	}
	write(w, 202, map[string]string{"message": "If this address can receive mail, a sign-in code has been sent. Wait 60 seconds before requesting another."})
	return nil
}
func (a *App) verifyCode(w http.ResponseWriter, r *http.Request) error {
	if err := a.limit(r, fmt.Sprintf("verify-ip:%x", a.codeHash("ip", remoteIP(r))), 30, 10*time.Minute); err != nil {
		return err
	}
	var in struct {
		Email  string `json:"email"`
		Code   string `json:"code"`
		Client string `json:"client"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	email, err := emailAddress(in.Email)
	if err != nil {
		return err
	}
	if len(in.Code) != 6 || (in.Client != "web" && in.Client != "native") {
		return bad("Enter the six-digit code and a supported client.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var stored []byte
	var valid bool
	err = tx.QueryRow(r.Context(), `UPDATE verification_challenges SET attempts=attempts+1 WHERE email=$1 AND attempts<5 AND consumed=false AND expires_at>now() RETURNING digest,true`, email).Scan(&stored, &valid)
	invalid := failure{400, "invalid_code", "The code is invalid or expired. Request another code."}
	if err == pgx.ErrNoRows {
		return invalid
	}
	if err != nil {
		return err
	}
	if !hmac.Equal(stored, a.codeHash(email, in.Code)) {
		if err = tx.Commit(r.Context()); err != nil {
			return err
		}
		return invalid
	}
	if _, err = tx.Exec(r.Context(), `UPDATE verification_challenges SET consumed=true WHERE email=$1`, email); err != nil {
		return err
	}
	return a.createSession(w, r, tx, email, in.Client)
}

// Local sign-in is registered only in development. It never sends email or
// pretends to verify ownership, and staging/production retain the OTP flow.
func (a *App) localSignIn(w http.ResponseWriter, r *http.Request) error {
	if !a.Options.LocalSignIn {
		return missing
	}
	if err := a.limit(r, fmt.Sprintf("local-sign-in:%x", a.codeHash("ip", remoteIP(r))), 30, 10*time.Minute); err != nil {
		return err
	}
	var in struct {
		Email  string `json:"email"`
		Client string `json:"client"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	email, err := emailAddress(in.Email)
	if err != nil {
		return err
	}
	if in.Client != "web" && in.Client != "native" {
		return bad("Choose a supported client.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	return a.createSession(w, r, tx, email, in.Client)
}

func (a *App) createSession(w http.ResponseWriter, r *http.Request, tx pgx.Tx, email, client string) error {
	var userID, status string
	err := tx.QueryRow(r.Context(), `INSERT INTO users(email) VALUES($1) ON CONFLICT(email) DO UPDATE SET email=excluded.email RETURNING id,status`, email).Scan(&userID, &status)
	if err != nil {
		return err
	}
	if status != "active" {
		return failure{403, "account_unavailable", "This account is unavailable. Contact support."}
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO community_profiles(user_id) VALUES($1) ON CONFLICT DO NOTHING;`, userID); err != nil {
		return err
	}
	raw, csrf := token(), token()
	label := r.UserAgent()
	if len(label) > 200 {
		label = label[:200]
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO sessions(token_hash,user_id,csrf_token,label,expires_at) VALUES($1,$2,$3,$4,now()+INTERVAL '7 days')`, digest(raw), userID, csrf, label); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	response := map[string]any{"csrf_token": csrf}
	if client == "web" {
		http.SetCookie(w, &http.Cookie{Name: "fufu_session", Value: raw, Path: "/", HttpOnly: true, Secure: a.Options.SecureCookies, SameSite: http.SameSiteStrictMode, MaxAge: 7 * 24 * 3600})
	} else {
		response["token"] = raw
	}
	write(w, 200, response)
	return nil
}

const meQuery = `SELECT jsonb_build_object('id',u.id,'email',u.email,'display_name',p.display_name,'bio',p.bio,'interests',p.interests,'birth_date',u.birth_date,'onboarded',u.birth_date IS NOT NULL,'role',u.role,'community_moderator',EXISTS(SELECT 1 FROM community_memberships cm WHERE cm.user_id=u.id AND cm.role='moderator'),'csrf_token',$2::text) FROM users u JOIN community_profiles p ON p.user_id=u.id WHERE u.id=$1`

func (a *App) me(w http.ResponseWriter, r *http.Request) error {
	id := who(r)
	return a.object(w, r, meQuery, id.ID, id.CSRF)
}
func (a *App) onboard(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		DisplayName string `json:"display_name"`
		BirthDate   string `json:"birth_date"`
		AcceptRules bool   `json:"accept_rules"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	birth, err := time.Parse("2006-01-02", in.BirthDate)
	if err != nil || birth.After(time.Now().UTC().AddDate(-18, 0, 0)) || birth.Before(time.Now().UTC().AddDate(-120, 0, 0)) {
		return bad("You must be at least 18. Enter your birthday as YYYY-MM-DD.")
	}
	if !bounded(in.DisplayName, 2, 50) || !in.AcceptRules {
		return bad("Enter a name and accept the community rules.")
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	result, err := tx.Exec(r.Context(), `UPDATE users SET birth_date=$2 WHERE id=$1 AND birth_date IS NULL`, who(r).ID, birth)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return bad("Onboarding is already complete. Contact support to correct your birthday.")
	}
	if _, err = tx.Exec(r.Context(), `UPDATE community_profiles SET display_name=$2 WHERE user_id=$1`, who(r).ID, strings.TrimSpace(in.DisplayName)); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	return a.me(w, r)
}
func (a *App) updateCommunityProfile(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		DisplayName string   `json:"display_name"`
		Bio         string   `json:"bio"`
		Interests   []string `json:"interests"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if err := a.screenText(in.DisplayName, in.Bio); err != nil {
		return err
	}
	if !bounded(in.DisplayName, 2, 50) || !bounded(in.Bio, 0, 500) || len(in.Interests) > 10 {
		return bad("Check your name, bio, and interests.")
	}
	if in.Interests == nil {
		in.Interests = []string{}
	}
	seen := map[string]bool{}
	for _, v := range in.Interests {
		if seen[v] {
			return bad("Choose each interest once.")
		}
		seen[v] = true
	}
	var count int
	if err := a.DB.QueryRow(r.Context(), `SELECT count(*) FROM interests WHERE id=ANY($1::text[])`, in.Interests).Scan(&count); err != nil {
		return err
	}
	if count != len(in.Interests) {
		return bad("Choose interests from the available list.")
	}
	_, err := a.DB.Exec(r.Context(), `UPDATE community_profiles SET display_name=$2,bio=$3,interests=$4 WHERE user_id=$1`, who(r).ID, strings.TrimSpace(in.DisplayName), strings.TrimSpace(in.Bio), in.Interests)
	if err != nil {
		return err
	}
	return a.me(w, r)
}
func (a *App) logout(w http.ResponseWriter, r *http.Request) error {
	_, err := a.DB.Exec(r.Context(), `DELETE FROM sessions WHERE id=$1`, who(r).SessionID)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: "fufu_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.Options.SecureCookies, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(204)
	return nil
}
func (a *App) sessions(w http.ResponseWriter, r *http.Request) error {
	return a.items(w, r, `SELECT jsonb_build_object('id',id,'label',label,'created_at',created_at,'expires_at',expires_at,'current',id=$2) FROM sessions WHERE user_id=$1 AND expires_at>now() ORDER BY created_at DESC LIMIT 50`, who(r).ID, who(r).SessionID)
}
func (a *App) revokeSession(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if !validID(id) {
		return missing
	}
	_, err := a.DB.Exec(r.Context(), `DELETE FROM sessions WHERE id=$1 AND user_id=$2`, id, who(r).ID)
	if err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
