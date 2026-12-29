package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"fufu/backend/internal/models"
)

type failingMail struct{}

func (failingMail) SendCode(context.Context, string, string) error {
	return errors.New("simulated email failure")
}
func TestFailedEmailAndContentPolicy(t *testing.T) {
	a, m := fixture(t)
	session, _ := member(t, a, m, "policy@example.test", "Policy")
	c := communityID(t, a, "developers")
	joinCommunity(t, a, session, c)
	a.Options.BlockedTerms = []string{"test-blocked-marker"}
	expect(t, request(t, a, "POST", "/api/v1/communities/"+c+"/posts", session, map[string]string{"body": "TEST-BLOCKED-MARKER", "client_id": "55555555-5555-4555-8555-555555555555"}), 400)
	if len(items(t, a, "/feed", session)) != 0 {
		t.Fatal("screened content stored")
	}
	a.Options.Mailer = failingMail{}
	expect(t, request(t, a, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": "failure@example.test"}), 503)
	var count int
	if err := a.DB.QueryRow(context.Background(), `SELECT count(*) FROM verification_challenges WHERE email='failure@example.test'`).Scan(&count); err != nil || count != 0 {
		t.Fatal("failed challenge retained", err)
	}
}
func TestPurgeRetriesFailedMediaRemoval(t *testing.T) {
	a, m := fixture(t)
	_, id, _ := datingMember(t, a, m, "purge@example.test", "nonbinary", []string{"nonbinary"})
	ctx := context.Background()
	if _, err := a.DB.Exec(ctx, `UPDATE users SET status='deleting' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.Exec(ctx, `INSERT INTO deletion_jobs(user_id) VALUES($1)`, id); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(a.Options.MediaDir, id+".jpg")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(path, "test-blocker")
	if err := os.WriteFile(child, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.Cleanup(ctx); err == nil {
		t.Fatal("expected simulated file removal failure")
	}
	var count int
	if err := a.DB.QueryRow(ctx, `SELECT count(*) FROM deletion_jobs WHERE user_id=$1`, id).Scan(&count); err != nil || count != 1 {
		t.Fatal("job not retained", err)
	}
	if err := os.Remove(child); err != nil {
		t.Fatal(err)
	}
	if err := a.Cleanup(ctx); err != nil {
		t.Fatal("retry failed", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("media directory remained")
	}
}
func TestOperationsAndSupportScope(t *testing.T) {
	a, m := fixture(t)
	admin, adminID := member(t, a, m, "admin@example.test", "Admin")
	memberSession, _ := member(t, a, m, "member@example.test", "Member")
	ctx := context.Background()
	if _, err := a.DB.Exec(ctx, `UPDATE users SET role='admin' WHERE id=$1`, adminID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.Exec(ctx, `UPDATE sessions SET admin_until=now()+interval '10 minutes' WHERE user_id=$1`, adminID); err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "GET", "/api/v1/admin/overview", memberSession, nil), 403)
	expect(t, request(t, a, "GET", "/api/v1/admin/overview", admin, nil), 200)
	input := models.CommunityInput{Slug: "test-community", Name: "Test Community", Description: "Synthetic test", Rules: "Be kind", Status: "active"}
	id := expect(t, request(t, a, "POST", "/api/v1/admin/communities", admin, input), 201)["id"].(string)
	input.Status = "archived"
	expect(t, request(t, a, "PATCH", "/api/v1/admin/communities/"+id, admin, input), 204)
	found := false
	for _, v := range items(t, a, "/communities", admin) {
		if v.(map[string]any)["id"] == id {
			found = true
		}
	}
	if !found {
		t.Fatal("admin cannot find archived community")
	}
	if len(items(t, a, "/admin/actions", admin)) != 2 {
		t.Fatal("missing administrative audit")
	}
	ticket := expect(t, request(t, a, "POST", "/api/v1/support/tickets", memberSession, map[string]string{"category": "help", "body": "Synthetic support request"}), 201)["id"].(string)
	expect(t, request(t, a, "GET", "/api/v1/admin/support", memberSession, nil), 403)
	if len(items(t, a, "/admin/support", admin)) != 1 {
		t.Fatal("support request missing")
	}
	expect(t, request(t, a, "PATCH", "/api/v1/admin/support/"+ticket, admin, map[string]any{"response": "Test response", "restore_account": false}), 204)
	if items(t, a, "/me/support", memberSession)[0].(map[string]any)["response"] != "Test response" {
		t.Fatal("response missing")
	}
	if len(items(t, a, "/me/support", admin)) != 0 {
		t.Fatal("support content leaked")
	}
	expect(t, request(t, a, "POST", "/api/v1/support/appeals", "", map[string]string{"email": "unknown@example.test", "body": "Synthetic appeal"}), 202)
}
