package main

import (
	"context"
	"net/http"
	"testing"
)

func TestPasswordRegistrationLoginAndRevocation(t *testing.T) {
	base, _ := fixture(t)
	opts := base.Options
	opts.PasswordSignIn = true
	opts.LocalSignIn = true
	a := newTestAPI(base.DB, opts)
	options := expect(t, request(t, a, "GET", "/api/v1/auth/options", "", nil), 200)
	if options["mode"] != "password" || options["email_code_required"] != false {
		t.Fatal("wrong auth mode")
	}
	for _, path := range []string{"/api/v1/auth/local-sign-in", "/api/v1/auth/request-code", "/api/v1/auth/verify-code"} {
		expect(t, request(t, a, "POST", path, "", map[string]string{}), 404)
	}
	email := "password@example.test"
	old := "my first long password"
	next := "my next longer password"
	input := map[string]string{"email": email, "password": "short", "client": "native"}
	expect(t, request(t, a, "POST", "/api/v1/auth/register", "", input), 400)
	input["password"] = old
	first := expect(t, request(t, a, "POST", "/api/v1/auth/register", "", input), 200)["token"].(string)
	expect(t, request(t, a, "POST", "/api/v1/auth/register", "", input), 409)
	me := expect(t, request(t, a, "GET", "/api/v1/me", first, nil), 200)
	if me["onboarded"] != false {
		t.Fatal("registration bypassed adult onboarding")
	}
	var hash string
	if err := a.DB.QueryRow(context.Background(), `SELECT password_hash FROM users WHERE email=$1`, email).Scan(&hash); err != nil || hash == old || hash == "" {
		t.Fatal("password not hashed")
	}
	input["password"] = "wrong password"
	expect(t, request(t, a, "POST", "/api/v1/auth/password-sign-in", "", input), 401)
	input["password"] = old
	second := expect(t, request(t, a, "POST", "/api/v1/auth/password-sign-in", "", input), 200)["token"].(string)
	expect(t, request(t, a, "PUT", "/api/v1/me/password", first, map[string]string{"current_password": "wrong", "new_password": next}), 400)
	expect(t, request(t, a, "PUT", "/api/v1/me/password", first, map[string]string{"current_password": old, "new_password": next}), 204)
	expect(t, request(t, a, "GET", "/api/v1/me", second, nil), 401)
	expect(t, request(t, a, "GET", "/api/v1/me", first, nil), 200)
	expect(t, request(t, a, "POST", "/api/v1/auth/password-sign-in", "", input), 401)
	input["password"] = next
	input["client"] = "web"
	r := request(t, a, "POST", "/api/v1/auth/password-sign-in", "", input)
	expect(t, r, 200)
	if len(r.Result().Cookies()) != 1 || !r.Result().Cookies()[0].HttpOnly || r.Result().Cookies()[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("web session cookie not protected")
	}
	if _, err := a.DB.Exec(context.Background(), `UPDATE users SET status='suspended' WHERE email=$1`, email); err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/password-sign-in", "", input), 403)
}

func TestPasswordRegistrationCannotClaimLegacyAccount(t *testing.T) {
	base, mail := fixture(t)
	_, id := member(t, base, mail, "legacy@example.test", "Legacy")
	opts := base.Options
	opts.PasswordSignIn = true
	a := newTestAPI(base.DB, opts)
	in := map[string]string{"email": "legacy@example.test", "password": "someone elses password", "client": "native"}
	expect(t, request(t, a, "POST", "/api/v1/auth/register", "", in), 409)
	expect(t, request(t, a, "POST", "/api/v1/auth/password-sign-in", "", in), 401)
	var unset bool
	if err := a.DB.QueryRow(context.Background(), `SELECT password_hash IS NULL FROM users WHERE id=$1`, id).Scan(&unset); err != nil || !unset {
		t.Fatal("legacy account claimed")
	}
}

func TestPasswordAccountDeletion(t *testing.T) {
	base, _ := fixture(t)
	opts := base.Options
	opts.PasswordSignIn = true
	a := newTestAPI(base.DB, opts)
	value := "deletion test password"
	token := expect(t, request(t, a, "POST", "/api/v1/auth/register", "", map[string]string{"email": "delete-password@example.test", "password": value, "client": "native"}), 200)["token"].(string)
	expect(t, request(t, a, "DELETE", "/api/v1/me", token, map[string]string{"password": value, "confirmation": "no"}), 400)
	expect(t, request(t, a, "DELETE", "/api/v1/me", token, map[string]string{"password": "wrong", "confirmation": "DELETE"}), 400)
	expect(t, request(t, a, "DELETE", "/api/v1/me", token, map[string]string{"code": "123456", "confirmation": "DELETE"}), 400)
	expect(t, request(t, a, "DELETE", "/api/v1/me", token, map[string]string{"password": value, "confirmation": "DELETE"}), 202)
	expect(t, request(t, a, "GET", "/api/v1/me", token, nil), 401)
	if err := a.Cleanup(context.Background()); err != nil {
		t.Fatal(err)
	}
	var exists bool
	if err := a.DB.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, "delete-password@example.test").Scan(&exists); err != nil || exists {
		t.Fatal("password account was not purged")
	}
}
