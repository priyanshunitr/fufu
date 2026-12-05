package app

import (
	"fmt"
	"fufu/backend/internal/password"
	"github.com/jackc/pgx/v5"
	"net/http"
	"time"
)

type passwordInput struct{ Email, Password, Client string }

func (a *App) passwordInput(w http.ResponseWriter, r *http.Request) (passwordInput, error) {
	var in passwordInput
	if err := decode(w, r, &in); err != nil {
		return in, err
	}
	email, err := emailAddress(in.Email)
	if err != nil {
		return in, err
	}
	in.Email = email
	if in.Client != "web" && in.Client != "native" {
		return in, bad("Choose a supported client.")
	}
	if len(in.Password) > 512 {
		return in, bad("Password is too long.")
	}
	return in, nil
}

func (a *App) registerPassword(w http.ResponseWriter, r *http.Request) error {
	if err := a.limit(r, fmt.Sprintf("register-ip:%x", a.codeHash("ip", remoteIP(r))), 10, time.Hour); err != nil {
		return err
	}
	in, err := a.passwordInput(w, r)
	if err != nil {
		return err
	}
	if !password.Valid(in.Password) {
		return bad("Choose a password with 12 to 128 characters.")
	}
	hash, err := password.Hash(r.Context(), in.Password)
	if err != nil {
		return err
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	result, err := tx.Exec(r.Context(), `INSERT INTO users(email,password_hash) VALUES($1,$2) ON CONFLICT(email) DO NOTHING`, in.Email, hash)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return failure{409, "account_exists", "An account already uses this email. Sign in or contact support."}
	}
	return a.createSession(w, r, tx, in.Email, in.Client)
}

func (a *App) passwordSignIn(w http.ResponseWriter, r *http.Request) error {
	if err := a.limit(r, fmt.Sprintf("password-ip:%x", a.codeHash("ip", remoteIP(r))), 30, 10*time.Minute); err != nil {
		return err
	}
	in, err := a.passwordInput(w, r)
	if err != nil {
		return err
	}
	if err = a.limit(r, fmt.Sprintf("password-email:%x", a.codeHash("email", in.Email)), 10, 10*time.Minute); err != nil {
		return err
	}
	var hash string
	err = a.DB.QueryRow(r.Context(), `SELECT COALESCE(password_hash,'') FROM users WHERE email=$1`, in.Email).Scan(&hash)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	valid, err := password.Verify(r.Context(), hash, in.Password)
	if err != nil {
		return err
	}
	if !valid {
		return failure{401, "invalid_credentials", "Email or password is incorrect."}
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	// Serialize against password changes. An old password must not create a new session after revocation.
	var current string
	err = tx.QueryRow(r.Context(), `SELECT COALESCE(password_hash,'') FROM users WHERE email=$1 FOR UPDATE`, in.Email).Scan(&current)
	if err != nil {
		return err
	}
	if current != hash {
		return failure{401, "invalid_credentials", "Email or password is incorrect."}
	}
	return a.createSession(w, r, tx, in.Email, in.Client)
}

func (a *App) changePassword(w http.ResponseWriter, r *http.Request) error {
	if err := a.limit(r, "password-change:"+who(r).ID, 5, 10*time.Minute); err != nil {
		return err
	}
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if !password.Valid(in.New) {
		return bad("Choose a password with 12 to 128 characters.")
	}
	var old string
	if err := a.DB.QueryRow(r.Context(), `SELECT COALESCE(password_hash,'') FROM users WHERE id=$1`, who(r).ID).Scan(&old); err != nil {
		return err
	}
	ok, err := password.Verify(r.Context(), old, in.Current)
	if err != nil {
		return err
	}
	if !ok {
		return failure{400, "invalid_credentials", "Current password is incorrect."}
	}
	hash, err := password.Hash(r.Context(), in.New)
	if err != nil {
		return err
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	result, err := tx.Exec(r.Context(), `UPDATE users SET password_hash=$1 WHERE id=$2 AND password_hash=$3`, hash, who(r).ID, old)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return bad("Your password changed. Please try again.")
	}
	if _, err = tx.Exec(r.Context(), `DELETE FROM sessions WHERE user_id=$1 AND id<>$2`, who(r).ID, who(r).SessionID); err != nil {
		return err
	}
	if err = tx.Commit(r.Context()); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}
