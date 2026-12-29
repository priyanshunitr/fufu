package main

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func TestChatsWithExistingLikes(t *testing.T) {
	a, mail := fixture(t)
	viewer, viewerID, _ := datingMember(t, a, mail, "viewer@example.test", "woman", []string{"man"})
	discoveryFixtures(t, a, 3)
	// Simulate decisions saved before introductions existed, with no threads.
	_, err := a.DB.Exec(context.Background(), `INSERT INTO dating_actions(actor_id,target_id,action,created_at)
		SELECT $1,id,'like',now()-interval '10 days' FROM users WHERE email LIKE 'card%@example.test'`, viewerID)
	if err != nil {
		t.Fatal(err)
	}
	sent := items(t, a, "/me/likes?filter=sent", viewer)
	if len(sent) != 3 || len(items(t, a, "/matches", viewer)) != 0 {
		t.Fatal("expected three saved likes and no conversations")
	}
	for _, row := range sent {
		if row.(map[string]any)["conversation_id"] != nil {
			t.Fatal("listing an existing like created a conversation")
		}
	}
	id := sent[0].(map[string]any)["id"].(string)
	profile := func() map[string]any {
		return expect(t, request(t, a, "GET", "/api/v1/dating-profiles/"+id, viewer, nil), 200)
	}
	if profile()["pending_like"] != true {
		t.Fatal("existing like missing from profile")
	}
	first := expect(t, request(t, a, "POST", "/api/v1/me/likes/"+id+"/message", viewer, sendBody(1)), 201)
	if profile()["pending_like"] != false {
		t.Fatal("profile still offers a new introduction")
	}
	inbox := items(t, a, "/matches", viewer)
	if len(inbox) != 1 || inbox[0].(map[string]any)["id"] != first["match_id"] {
		t.Fatal("missing conversation after introduction")
	}
	expect(t, request(t, a, "POST", "/api/v1/matches/"+first["match_id"].(string)+"/messages", viewer, sendBody(2)), 400)
}

func sendBody(n int) map[string]string {
	return map[string]string{"body": fmt.Sprintf("Hello %d", n), "client_id": fmt.Sprintf("12345678-1234-4234-8234-%012d", n)}
}

func TestLikesAndIntroduction(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, _ := datingMember(t, a, m, "alice@example.test", "woman", []string{"man"})
	bob, bobID, _ := datingMember(t, a, m, "bob@example.test", "man", []string{"woman"})
	target := "/api/v1/me/likes/" + bobID
	like := func() {
		expect(t, request(t, a, "POST", "/api/v1/dating-actions", alice, map[string]string{"target_id": bobID, "action": "like"}), 200)
	}
	expect(t, request(t, a, "POST", target+"/message", alice, sendBody(1)), 404)
	like()
	if len(items(t, a, "/me/likes", alice)) != 1 || len(items(t, a, "/me/likes?filter=received", bob)) != 1 || len(items(t, a, "/me/likes", bob)) != 0 {
		t.Fatal("wrong like direction")
	}
	expect(t, request(t, a, "DELETE", target, alice, nil), 204)
	if len(items(t, a, "/me/likes?filter=received", bob)) != 0 || len(items(t, a, "/discovery", alice)) != 1 {
		t.Fatal("undo failed")
	}
	like()
	first := expect(t, request(t, a, "POST", target+"/message", alice, sendBody(1)), 201)
	id := first["match_id"].(string)
	path := "/api/v1/matches/" + id
	if retry := expect(t, request(t, a, "POST", target+"/message", alice, sendBody(1)), 201); retry["id"] != first["id"] {
		t.Fatal("retry duplicated introduction")
	}
	expect(t, request(t, a, "POST", target+"/message", alice, sendBody(2)), 400)
	expect(t, request(t, a, "POST", path+"/messages", alice, sendBody(2)), 400)
	expect(t, request(t, a, "DELETE", target, alice, nil), 404)
	if len(items(t, a, "/me/likes?filter=matches", alice)) != 0 || len(items(t, a, "/notifications", bob)) != 1 {
		t.Fatal("unexpected match or duplicate notification")
	}
	if r := items(t, a, "/me/likes?filter=received", bob)[0].(map[string]any); r["conversation_id"] != id {
		t.Fatal("missing introduction")
	}
	if r := items(t, a, "/matches", bob)[0].(map[string]any); r["phase"] != "reply" || r["mutual"] != false {
		t.Fatalf("wrong inbox state: %v", r)
	}
	if r := expect(t, request(t, a, "GET", path, alice, nil), 200); r["phase"] != "waiting" {
		t.Fatal("not waiting")
	}
	expect(t, request(t, a, "PUT", path+"/read", bob, map[string]any{"message_id": first["id"]}), 204)
	expect(t, request(t, a, "POST", path+"/messages", alice, sendBody(2)), 400)
	expect(t, request(t, a, "POST", path+"/messages", bob, sendBody(3)), 201)
	expect(t, request(t, a, "POST", path+"/messages", alice, sendBody(4)), 201)
	expect(t, request(t, a, "POST", path+"/messages", alice, sendBody(5)), 201)
	if len(items(t, a, "/me/likes?filter=matches", bob)) != 0 {
		t.Fatal("reply counted as a like")
	}
	match := expect(t, request(t, a, "POST", "/api/v1/dating-actions", bob, map[string]string{"target_id": aliceID, "action": "like"}), 200)
	if match["match_id"] != id || len(items(t, a, "/me/likes?filter=matches", bob)) != 1 || len(items(t, a, "/me/likes", alice)) != 0 {
		t.Fatal("like back should upgrade the same conversation")
	}
	if len(items(t, a, "/matches/"+id+"/messages", bob)) != 4 {
		t.Fatal("lost messages")
	}
}

func TestConcurrentIntroductionsAndLikeBack(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, _ := datingMember(t, a, m, "a@example.test", "woman", []string{"man"})
	bob, bobID, _ := datingMember(t, a, m, "b@example.test", "man", []string{"woman"})
	expect(t, request(t, a, "POST", "/api/v1/dating-actions", alice, map[string]string{"target_id": bobID, "action": "like"}), 200)
	path := "/api/v1/me/likes/" + bobID + "/message"
	var wg sync.WaitGroup
	codes := make(chan int, 5)
	for i := range 5 {
		wg.Add(1)
		go func() { defer wg.Done(); codes <- request(t, a, "POST", path, alice, sendBody(i)).Code }()
	}
	wg.Wait()
	close(codes)
	accepted := 0
	for code := range codes {
		if code == 201 {
			accepted++
		} else if code != 400 {
			t.Fatalf("status %d", code)
		}
	}
	if accepted != 1 {
		t.Fatalf("%d accepted", accepted)
	}
	id := expect(t, request(t, a, "POST", "/api/v1/dating-actions", bob, map[string]string{"target_id": aliceID, "action": "like"}), 200)["match_id"].(string)
	thread := "/api/v1/matches/" + id
	for _, participant := range []string{alice, bob} {
		detail := expect(t, request(t, a, "GET", thread, participant, nil), 200)
		inbox := items(t, a, "/matches", participant)
		if detail["mutual"] != true || detail["phase"] != "open" || len(inbox) != 1 || inbox[0].(map[string]any)["phase"] != "open" {
			t.Fatal("a like back must open the original thread for both participants")
		}
	}
	expect(t, request(t, a, "POST", thread+"/messages", alice, sendBody(7)), 201)
	expect(t, request(t, a, "POST", thread+"/messages", alice, sendBody(8)), 201)
	if len(items(t, a, "/matches/"+id+"/messages", bob)) != 3 {
		t.Fatal("expected one introduction and two follow-ups without a written reply")
	}
	expect(t, request(t, a, "PUT", "/api/v1/me/blocks/"+aliceID, bob, nil), 204)
	expect(t, request(t, a, "POST", path, alice, sendBody(8)), 404)
	if len(items(t, a, "/me/likes?filter=matches", alice)) != 0 || len(items(t, a, "/matches", alice)) != 0 {
		t.Fatal("blocked connection exposed")
	}
}

func TestMutualLikeOpensChatBeforeFirstMessage(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, _ := datingMember(t, a, m, "a@example.test", "woman", []string{"man"})
	bob, bobID, _ := datingMember(t, a, m, "b@example.test", "man", []string{"woman"})
	expect(t, request(t, a, "POST", "/api/v1/dating-actions", alice, map[string]string{"target_id": bobID, "action": "like"}), 200)
	id := expect(t, request(t, a, "POST", "/api/v1/dating-actions", bob, map[string]string{"target_id": aliceID, "action": "like"}), 200)["match_id"].(string)
	path := "/api/v1/matches/" + id
	for _, participant := range []string{alice, bob} {
		if expect(t, request(t, a, "GET", path, participant, nil), 200)["phase"] != "open" {
			t.Fatal("new mutual match should be open before either person writes")
		}
	}
	// The like back may arrive while the first sender still has the introduction form open.
	first := expect(t, request(t, a, "POST", "/api/v1/me/likes/"+bobID+"/message", alice, sendBody(1)), 201)
	if first["match_id"] != id {
		t.Fatal("introduction created a separate conversation")
	}
	expect(t, request(t, a, "POST", path+"/messages", alice, sendBody(2)), 201)
	expect(t, request(t, a, "DELETE", path, bob, nil), 204)
	expect(t, request(t, a, "POST", path+"/messages", alice, sendBody(3)), 400)
}

func TestIntroductionRespectsPassAndVisibility(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, _ := datingMember(t, a, m, "a@example.test", "woman", []string{"man"})
	bob, bobID, photo := datingMember(t, a, m, "b@example.test", "man", []string{"woman"})
	expect(t, request(t, a, "POST", "/api/v1/dating-actions", alice, map[string]string{"target_id": bobID, "action": "like"}), 200)
	expect(t, request(t, a, "POST", "/api/v1/dating-actions", bob, map[string]string{"target_id": aliceID, "action": "pass"}), 200)
	path := "/api/v1/me/likes/" + bobID + "/message"
	expect(t, request(t, a, "POST", path, alice, sendBody(1)), 404)
	if len(items(t, a, "/me/likes?filter=received", bob)) != 0 {
		t.Fatal("passed like remained visible")
	}
	expect(t, request(t, a, "DELETE", "/api/v1/me/passes", bob, nil), 204)
	expect(t, request(t, a, "POST", path, alice, sendBody(2)), 201)
	expect(t, request(t, a, "DELETE", "/api/v1/me/dating-profile/discovery", bob, nil), 204)
	expect(t, request(t, a, "GET", "/api/v1/media/"+photo, alice, nil), 404)
	if len(items(t, a, "/me/likes", alice)) != 0 {
		t.Fatal("introduction granted profile access after pause")
	}
}
