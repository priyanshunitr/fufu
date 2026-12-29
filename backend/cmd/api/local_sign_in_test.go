package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocalSignInDisabledByDefault(t *testing.T) {
	a, _ := fixture(t)
	options := expect(t, request(t, a, "GET", "/api/v1/auth/options", "", nil), 200)
	if options["email_code_required"] != true {
		t.Fatal("non-development authentication must require verification")
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/local-sign-in", "", map[string]string{"email": "local@example.test", "client": "native"}), 404)
}

func TestLocalSignInPersistsAccountAndEnforcesAgeStatusAndCSRF(t *testing.T) {
	base, mail := fixture(t)
	opts := base.Options
	opts.LocalSignIn = true
	a := newTestAPI(base.DB, opts)
	if expect(t, request(t, a, "GET", "/api/v1/auth/options", "", nil), 200)["email_code_required"] != false {
		t.Fatal("local sign-in not advertised")
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/local-sign-in", "", map[string]string{"email": "invalid", "client": "native"}), 400)
	expect(t, request(t, a, "POST", "/api/v1/auth/local-sign-in", "", map[string]string{"email": "local@example.test", "client": "bad"}), 400)
	in := map[string]string{"email": " Local@Example.test ", "client": "native"}
	token := expect(t, request(t, a, "POST", "/api/v1/auth/local-sign-in", "", in), 200)["token"].(string)
	expect(t, request(t, a, "POST", "/api/v1/me/onboarding", token, map[string]any{"display_name": "Local", "birth_date": "2020-01-01", "accept_rules": true}), 400)
	me := expect(t, request(t, a, "POST", "/api/v1/me/onboarding", token, map[string]any{"display_name": "Local", "birth_date": "2000-01-01", "accept_rules": true}), 200)
	again := expect(t, request(t, a, "POST", "/api/v1/auth/local-sign-in", "", in), 200)["token"].(string)
	returning := expect(t, request(t, a, "GET", "/api/v1/me", again, nil), 200)
	if returning["id"] != me["id"] || returning["onboarded"] != true {
		t.Fatal("returning user lost account")
	}
	if len(mail.codes) != 0 {
		t.Fatal("local sign-in sent an email")
	}
	in["client"] = "web"
	web := request(t, a, "POST", "/api/v1/auth/local-sign-in", "", in)
	response := expect(t, web, 200)
	if response["token"] != nil || response["csrf_token"] == nil {
		t.Fatal("web response must use cookie and CSRF")
	}
	cookies := web.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatal("missing protected cookie")
	}
	for _, withCSRF := range []bool{false, true} {
		req := httptest.NewRequest("POST", "/api/v1/auth/logout", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookies[0])
		if withCSRF {
			req.Header.Set("X-CSRF-Token", response["csrf_token"].(string))
		}
		rr := httptest.NewRecorder()
		a.ServeHTTP(rr, req)
		if withCSRF {
			expect(t, rr, 204)
		} else {
			expect(t, rr, 403)
		}
	}
	if _, err := a.DB.Exec(context.Background(), "UPDATE users SET status='suspended' WHERE id=$1", me["id"]); err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/local-sign-in", "", in), 403)
}
