package main

import (
	"context"
	"fmt"
	"net/url"
	"testing"
)

func communityID(t *testing.T, a *testAPI, slug string) string {
	t.Helper()
	var id string
	if err := a.DB.QueryRow(context.Background(), `SELECT id FROM communities WHERE slug=$1`, slug).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
func joinCommunity(t *testing.T, a *testAPI, session, id string) {
	t.Helper()
	expect(t, request(t, a, "PUT", "/api/v1/communities/"+id+"/membership", session, nil), 204)
}
func newPost(t *testing.T, a *testAPI, session, community string) string {
	t.Helper()
	return expect(t, request(t, a, "POST", "/api/v1/communities/"+community+"/posts", session, map[string]string{"body": "Local test discussion", "title": "Test", "client_id": "11111111-1111-4111-8111-111111111111"}), 201)["id"].(string)
}
func items(t *testing.T, a *testAPI, path, session string) []any {
	t.Helper()
	return expect(t, request(t, a, "GET", "/api/v1"+path, session, nil), 200)["items"].([]any)
}
func TestCommunityMembershipRepliesBlocksAndModeration(t *testing.T) {
	a, m := fixture(t)
	ctx := context.Background()
	alice, aliceID := member(t, a, m, "alice@example.test", "Alice")
	bob, bobID := member(t, a, m, "bob@example.test", "Bob")
	mod, modID := member(t, a, m, "mod@example.test", "Scoped moderator")
	dev := communityID(t, a, "developers")
	design := communityID(t, a, "designers")
	joinCommunity(t, a, alice, dev)
	post := newPost(t, a, alice, dev)
	expect(t, request(t, a, "GET", "/api/v1/posts/"+post, bob, nil), 404)
	if len(items(t, a, "/feed", bob)) != 0 {
		t.Fatal("non-member saw feed")
	}
	joinCommunity(t, a, bob, dev)
	expect(t, request(t, a, "PATCH", "/api/v1/posts/"+post, bob, map[string]string{"title": "Hijack", "body": "no"}), 404)
	for i := 0; i < 2; i++ {
		expect(t, request(t, a, "PUT", "/api/v1/posts/"+post+"/reaction", bob, nil), 204)
	}
	p := expect(t, request(t, a, "GET", "/api/v1/posts/"+post, bob, nil), 200)
	if p["reaction_count"].(float64) != 1 {
		t.Fatal("duplicate reaction")
	}
	replyBody := map[string]string{"body": "A reply", "client_id": "22222222-2222-4222-8222-222222222222"}
	reply := expect(t, request(t, a, "POST", "/api/v1/posts/"+post+"/comments", bob, replyBody), 201)["id"].(string)
	again := expect(t, request(t, a, "POST", "/api/v1/posts/"+post+"/comments", bob, replyBody), 201)["id"].(string)
	if reply != again {
		t.Fatal("duplicate reply")
	}
	expect(t, request(t, a, "POST", "/api/v1/posts/"+post+"/comments", alice, map[string]string{"body": "Thread reply", "parent_id": reply, "client_id": "66666666-6666-4666-8666-666666666666"}), 201)
	comments := items(t, a, "/posts/"+post+"/comments", bob)
	if len(comments) != 2 || comments[0].(map[string]any)["parent_preview"] == nil {
		t.Fatal("thread context missing")
	}
	if len(items(t, a, "/notifications", alice)) != 1 {
		t.Fatal("reply notification missing or duplicate")
	}
	report := expect(t, request(t, a, "POST", "/api/v1/reports", bob, map[string]string{"post_id": post, "category": "spam", "details": "Test report"}), 201)["id"].(string)
	joinCommunity(t, a, mod, design)
	_, err := a.DB.Exec(ctx, `UPDATE community_memberships SET role='moderator' WHERE user_id=$1;`, modID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.DB.Exec(ctx, `UPDATE sessions SET admin_until=now()+interval '10 minutes' WHERE user_id=$1`, modID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items(t, a, "/admin/reports", mod)) != 0 {
		t.Fatal("scoped moderator saw unrelated report")
	}
	expect(t, request(t, a, "PATCH", "/api/v1/admin/reports/"+report, mod, map[string]string{"action": "remove", "note": "Test action"}), 404)
	joinCommunity(t, a, mod, dev)
	_, err = a.DB.Exec(ctx, `UPDATE community_memberships SET role='moderator' WHERE user_id=$1`, modID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items(t, a, "/admin/reports", mod)) != 1 {
		t.Fatal("assigned moderator cannot see report")
	}
	expect(t, request(t, a, "PATCH", "/api/v1/admin/reports/"+report, mod, map[string]string{"action": "suspend", "note": "Not allowed"}), 403)
	expect(t, request(t, a, "PUT", "/api/v1/me/blocks/"+bobID, alice, nil), 204)
	expect(t, request(t, a, "GET", "/api/v1/posts/"+post, bob, nil), 404)
	if len(items(t, a, "/notifications", alice)) != 0 {
		t.Fatal("blocked notification leaked")
	}
	expect(t, request(t, a, "DELETE", "/api/v1/me/blocks/"+bobID, alice, nil), 204)
	expect(t, request(t, a, "DELETE", "/api/v1/communities/"+dev+"/membership", alice, nil), 204)
	if len(items(t, a, "/me/posts", alice)) != 1 {
		t.Fatal("owner lost content management")
	}
	expect(t, request(t, a, "PATCH", "/api/v1/posts/"+post, alice, map[string]string{"title": "Edited", "body": "Updated after leaving"}), 204)
	expect(t, request(t, a, "PATCH", "/api/v1/admin/reports/"+report, mod, map[string]string{"action": "remove", "note": "Test removal"}), 204)
	expect(t, request(t, a, "GET", "/api/v1/posts/"+post, bob, nil), 404)
	var evidence string
	err = a.DB.QueryRow(ctx, `SELECT evidence->>'body' FROM reports WHERE id=$1`, report).Scan(&evidence)
	if err != nil || evidence != "Local test discussion" {
		t.Fatal("evidence not preserved", err)
	}
	_ = aliceID
}
func TestFeedCursorAndArchive(t *testing.T) {
	a, m := fixture(t)
	session, id := member(t, a, m, "pages@example.test", "Pages")
	c := communityID(t, a, "developers")
	joinCommunity(t, a, session, c)
	for i := 0; i < 35; i++ {
		_, err := a.DB.Exec(context.Background(), `INSERT INTO posts(community_id,author_id,client_id,body) VALUES($1,$2,gen_random_uuid(),$3)`, c, id, fmt.Sprint("Post ", i))
		if err != nil {
			t.Fatal(err)
		}
	}
	first := expect(t, request(t, a, "GET", "/api/v1/feed", session, nil), 200)
	if len(first["items"].([]any)) != 30 {
		t.Fatal("page size")
	}
	second := expect(t, request(t, a, "GET", "/api/v1/feed?cursor="+url.QueryEscape(first["next_cursor"].(string)), session, nil), 200)
	if len(second["items"].([]any)) != 5 || second["next_cursor"] != nil {
		t.Fatal("second page")
	}
	seen := map[string]bool{}
	for _, v := range append(first["items"].([]any), second["items"].([]any)...) {
		id := v.(map[string]any)["id"].(string)
		if seen[id] {
			t.Fatal("cursor overlap")
		}
		seen[id] = true
	}
	expect(t, request(t, a, "GET", "/api/v1/feed?cursor=bad", session, nil), 400)
	_, err := a.DB.Exec(context.Background(), `UPDATE communities SET status='archived' WHERE id=$1`, c)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "POST", "/api/v1/communities/"+c+"/posts", session, map[string]string{"body": "Cannot write", "client_id": "33333333-3333-4333-8333-333333333333"}), 400)
	if len(items(t, a, "/feed", session)) != 30 {
		t.Fatal("archived history unavailable")
	}
}
