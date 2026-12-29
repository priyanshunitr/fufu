package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fufu/backend/internal/services"
	"fufu/backend/internal/testdb"
	"fufu/backend/migrations"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp/totp"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Keep access to the route table and cleanup jobs in tests only.
type testAPI struct {
	http.Handler
	*services.CleanupService
	router *gin.Engine
}

func newTestAPI(db *pgxpool.Pool, opts services.Options) *testAPI {
	features := services.New(db, opts)
	router := newAPIRouter(features)
	return &testAPI{
		Handler:        newHTTPHandler(db, nil, router),
		CleanupService: features.Cleanup,
		router:         router,
	}
}

type fakeMail struct {
	mu    sync.Mutex
	codes map[string]string
}

func (m *fakeMail) SendCode(_ context.Context, email, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[email] = code
	return nil
}
func fixture(t *testing.T) (*testAPI, *fakeMail) {
	t.Helper()
	db := testdb.New(t)
	if err := migrations.Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	mail := &fakeMail{codes: map[string]string{}}
	return newTestAPI(db, services.Options{Secret: "test-only-random-secret-32-characters-long", MediaDir: t.TempDir(), Mailer: mail}), mail
}
func request(t *testing.T, a *testAPI, method, path, session string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var data bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&data).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &data)
	req.RemoteAddr = "127.0.0.1:4321"
	req.Header.Set("Content-Type", "application/json")
	if session != "" {
		req.Header.Set("Authorization", "Bearer "+session)
	}
	rr := httptest.NewRecorder()
	a.ServeHTTP(rr, req)
	return rr
}
func expect(t *testing.T, rr *httptest.ResponseRecorder, code int) map[string]any {
	t.Helper()
	if rr.Code != code {
		t.Fatalf("status=%d want=%d body=%s", rr.Code, code, rr.Body.String())
	}
	result := map[string]any{}
	if rr.Body.Len() > 0 {
		_ = json.Unmarshal(rr.Body.Bytes(), &result)
	}
	return result
}
func member(t *testing.T, a *testAPI, m *fakeMail, email, name string) (string, string) {
	t.Helper()
	expect(t, request(t, a, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": email}), 202)
	session := expect(t, request(t, a, "POST", "/api/v1/auth/verify-code", "", map[string]string{"email": email, "code": m.codes[email], "client": "native"}), 200)["token"].(string)
	me := expect(t, request(t, a, "POST", "/api/v1/me/onboarding", session, map[string]any{"display_name": name, "birth_date": "2000-01-01", "accept_rules": true}), 200)
	return session, me["id"].(string)
}
func TestAccountVerificationAgeAndRevocation(t *testing.T) {
	a, m := fixture(t)
	ctx := context.Background()
	expect(t, request(t, a, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": "test@example.test"}), 202)
	for i := 0; i < 5; i++ {
		expect(t, request(t, a, "POST", "/api/v1/auth/verify-code", "", map[string]string{"email": "test@example.test", "code": "xxxxxx", "client": "native"}), 400)
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/verify-code", "", map[string]string{"email": "test@example.test", "code": m.codes["test@example.test"], "client": "native"}), 400)
	_, err := a.DB.Exec(ctx, `DELETE FROM verification_challenges`)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": "test@example.test"}), 202)
	code := m.codes["test@example.test"]
	auth := expect(t, request(t, a, "POST", "/api/v1/auth/verify-code", "", map[string]string{"email": "test@example.test", "code": code, "client": "native"}), 200)
	session := auth["token"].(string)
	expect(t, request(t, a, "POST", "/api/v1/auth/verify-code", "", map[string]string{"email": "test@example.test", "code": code, "client": "native"}), 400)
	expect(t, request(t, a, "POST", "/api/v1/me/onboarding", session, map[string]any{"display_name": "Young", "birth_date": time.Now().AddDate(-17, 0, 0).Format("2006-01-02"), "accept_rules": true}), 400)
	expect(t, request(t, a, "POST", "/api/v1/me/onboarding", session, map[string]any{"display_name": "Test Person", "birth_date": "2000-01-01", "accept_rules": true}), 200)
	expect(t, request(t, a, "POST", "/api/v1/auth/logout", session, nil), 204)
	expect(t, request(t, a, "GET", "/api/v1/me", session, nil), 401)
}
func TestWebCookieCSRFAndExpiredCode(t *testing.T) {
	a, m := fixture(t)
	email := "web@example.test"
	expect(t, request(t, a, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": email}), 202)
	_, err := a.DB.Exec(context.Background(), `UPDATE verification_challenges SET expires_at=now()-INTERVAL '1 second'`)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/verify-code", "", map[string]string{"email": email, "code": m.codes[email], "client": "web"}), 400)
	_, _ = a.DB.Exec(context.Background(), `DELETE FROM verification_challenges`)
	expect(t, request(t, a, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": email}), 202)
	rr := request(t, a, "POST", "/api/v1/auth/verify-code", "", map[string]string{"email": email, "code": m.codes[email], "client": "web"})
	auth := expect(t, rr, 200)
	if _, ok := auth["token"]; ok {
		t.Fatal("web token leaked to JavaScript")
	}
	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatal("missing HttpOnly cookie")
	}
	for _, csrf := range []string{"", auth["csrf_token"].(string)} {
		req := httptest.NewRequest("POST", "/api/v1/auth/logout", nil)
		req.AddCookie(cookies[0])
		req.Header.Set("X-CSRF-Token", csrf)
		result := httptest.NewRecorder()
		a.ServeHTTP(result, req)
		expected := 204
		if csrf == "" {
			expected = 403
		}
		expect(t, result, expected)
	}
}
func TestPrivateMediaAndModeratorMFA(t *testing.T) {
	a, m := fixture(t)
	session, owner := member(t, a, m, "one@example.test", "One")
	other, _ := member(t, a, m, "two@example.test", "Two")
	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)
	part, _ := writer.CreateFormFile("photo", "photo.jpg")
	_ = jpeg.Encode(part, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil)
	_ = writer.Close()
	req := httptest.NewRequest("POST", "/api/v1/me/photos", &payload)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+session)
	rr := httptest.NewRecorder()
	a.ServeHTTP(rr, req)
	id := expect(t, rr, 201)["id"].(string)
	expect(t, request(t, a, "GET", "/api/v1/media/"+id, other, nil), 404)
	if request(t, a, "GET", "/api/v1/media/"+id, session, nil).Code != http.StatusOK {
		t.Fatal("owner photo unavailable")
	}
	expect(t, request(t, a, "GET", "/api/v1/admin/reports", session, nil), 403)
	secret := "JBSWY3DPEHPK3PXP"
	encrypted, _ := services.EncryptSecret(a.Options.Secret, secret)
	_, err := a.DB.Exec(context.Background(), `UPDATE users SET role='admin',admin_totp=$2 WHERE id=$1`, owner, encrypted)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "GET", "/api/v1/admin/reports", session, nil), 403)
	code, _ := totp.GenerateCode(secret, time.Now())
	expect(t, request(t, a, "POST", "/api/v1/admin/step-up", session, map[string]string{"code": code}), 200)
	expect(t, request(t, a, "POST", "/api/v1/admin/step-up", session, map[string]string{"code": code}), 403)
	r := request(t, a, "GET", "/api/v1/admin/reports", session, nil)
	expect(t, r, 200)
	if strings.Contains(r.Body.String(), "email") {
		t.Fatal("unexpected account data")
	}
}
