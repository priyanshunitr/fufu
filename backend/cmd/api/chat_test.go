package main

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func matchedPair(t *testing.T, a *testAPI, m *fakeMail) (string, string, string, string, string) {
	t.Helper()
	alice, aliceID, _ := datingMember(t, a, m, "alice@example.test", "woman", []string{"man"})
	bob, bobID, _ := datingMember(t, a, m, "bob@example.test", "man", []string{"woman"})
	expect(t, request(t, a, "POST", "/api/v1/dating-actions", alice, map[string]string{"target_id": bobID, "action": "like"}), 200)
	match := expect(t, request(t, a, "POST", "/api/v1/dating-actions", bob, map[string]string{"target_id": aliceID, "action": "like"}), 200)["match_id"].(string)
	return alice, aliceID, bob, bobID, match
}
func TestChatRetryReadUnmatchAndReports(t *testing.T) {
	a, m := fixture(t)
	alice, _, bob, _, match := matchedPair(t, a, m)
	other, _ := member(t, a, m, "other@example.test", "Other")
	path := "/api/v1/matches/" + match
	body := map[string]string{"body": "A private test message", "client_id": "11111111-1111-4111-8111-111111111111"}
	expect(t, request(t, a, "GET", path+"/messages", other, nil), 404)
	expect(t, request(t, a, "POST", path+"/messages", other, body), 404)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); expect(t, request(t, a, "POST", path+"/messages", alice, body), 201) }()
	}
	wg.Wait()
	messages := items(t, a, "/matches/"+match+"/messages", bob)
	if len(messages) != 1 {
		t.Fatal("duplicate messages")
	}
	id := messages[0].(map[string]any)["id"].(string)
	inbox := items(t, a, "/matches", bob)
	if inbox[0].(map[string]any)["last_message"] != body["body"] {
		t.Fatal("inbox preview does not contain the latest message")
	}
	if len(items(t, a, "/matches", other)) != 0 {
		t.Fatal("inbox preview exposed another person's conversation")
	}
	if inbox[0].(map[string]any)["unread"] != float64(1) {
		t.Fatalf("wrong unread count: %v", inbox)
	}
	expect(t, request(t, a, "PUT", path+"/read", bob, map[string]string{"message_id": id}), 204)
	inbox = items(t, a, "/matches", bob)
	if inbox[0].(map[string]any)["unread"] != float64(0) {
		t.Fatal("read state not updated")
	}
	expect(t, request(t, a, "DELETE", path, alice, nil), 204)
	expect(t, request(t, a, "POST", path+"/messages", alice, body), 400)
	if len(items(t, a, "/matches/"+match+"/messages", bob)) != 1 {
		t.Fatal("ended history missing")
	}
	expect(t, request(t, a, "POST", "/api/v1/reports", bob, map[string]string{"message_id": id, "category": "harassment", "details": "Test report after unmatch"}), 201)
	expect(t, request(t, a, "DELETE", path+"/inbox", bob, nil), 204)
	if len(items(t, a, "/matches", bob)) != 0 {
		t.Fatal("hidden conversation remained in inbox")
	}
}
func TestBlockRevocationAndNotificationPreferences(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, bob, bobID, match := matchedPair(t, a, m)
	path := "/api/v1/matches/" + match
	expect(t, request(t, a, "PUT", "/api/v1/me/notification-preferences", bob, map[string]bool{"community": true, "dating": false}), 204)
	expect(t, request(t, a, "POST", path+"/messages", alice, map[string]string{"body": "Muted notification", "client_id": "22222222-2222-4222-8222-222222222222"}), 201)
	if len(items(t, a, "/notifications", bob)) != 1 {
		t.Fatal("muted notification created")
	}
	expect(t, request(t, a, "PUT", "/api/v1/me/blocks/"+bobID, alice, nil), 204)
	expect(t, request(t, a, "GET", path+"/messages", bob, nil), 404)
	expect(t, request(t, a, "POST", path+"/messages", bob, map[string]string{"body": "Blocked", "client_id": "33333333-3333-4333-8333-333333333333"}), 404)
	if len(items(t, a, "/notifications", bob)) != 0 {
		t.Fatal("blocked notification exposed")
	}
	expect(t, request(t, a, "DELETE", "/api/v1/me/blocks/"+bobID, alice, nil), 204)
	expect(t, request(t, a, "POST", path+"/messages", bob, map[string]string{"body": "Ended", "client_id": "33333333-3333-4333-8333-333333333333"}), 400)
	_, err := a.DB.Exec(context.Background(), `DELETE FROM sessions WHERE user_id=$1`, aliceID)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "GET", path+"/messages", alice, nil), 401)
}
func TestAccountDeletionPurgeAcrossStorage(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, bob, _, match := matchedPair(t, a, m)
	c := communityID(t, a, "developers")
	joinCommunity(t, a, alice, c)
	post := newPost(t, a, alice, c)
	joinCommunity(t, a, bob, c)
	expect(t, request(t, a, "POST", "/api/v1/matches/"+match+"/messages", alice, map[string]string{"body": "Remove with account", "client_id": "44444444-4444-4444-8444-444444444444"}), 201)
	ctx := context.Background()
	_, err := a.DB.Exec(ctx, `UPDATE verification_challenges SET created_at=now()-interval '2 minutes' WHERE email='alice@example.test'`)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": "alice@example.test"}), 202)
	expect(t, request(t, a, "DELETE", "/api/v1/me", alice, map[string]string{"code": m.codes["alice@example.test"], "confirmation": "DELETE"}), 202)
	expect(t, request(t, a, "GET", "/api/v1/me", alice, nil), 401)
	expect(t, request(t, a, "GET", "/api/v1/posts/"+post, bob, nil), 404)
	if err = a.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	if err = a.Cleanup(ctx); err != nil {
		t.Fatal("repeat cleanup", err)
	}
	for _, table := range []string{"users", "deletion_jobs", "messages", "matches"} {
		var count int
		query := "SELECT count(*) FROM " + table
		if table == "users" {
			query += " WHERE id='" + aliceID + "'"
		}
		if err = a.DB.QueryRow(ctx, query).Scan(&count); err != nil || count != 0 {
			t.Fatal("purge incomplete", table, count, err)
		}
	}
	if _, err = os.Stat(filepath.Join(a.Options.MediaDir, aliceID+".jpg")); !os.IsNotExist(err) {
		t.Fatal("media remains", err)
	}
}
