package main

import (
	"context"
	"fmt"
	"testing"
)

// Same creation time and overlapping scores exercise the final UUID tie breaker.
func discoveryFixtures(t *testing.T, a *testAPI, count int) {
	t.Helper()
	_, err := a.DB.Exec(context.Background(), `
		WITH people AS (
			INSERT INTO users(email,birth_date)
			SELECT 'card' || n || '@example.test', current_date - interval '24 years'
			FROM generate_series(1,$1::int) n RETURNING id,email
		), profiles AS (
			INSERT INTO community_profiles(user_id,display_name,interests)
			SELECT id,split_part(email,'@',1),ARRAY['music'] FROM people
		), photos AS (
			INSERT INTO media(owner_id,file_key) SELECT id,id::text || '.jpg' FROM people
		)
		INSERT INTO dating_profiles(user_id,bio,gender,interested_in,min_age,max_age,intention,discoverable)
		SELECT id,'Fictional profile','man',ARRAY['woman'],18,40,'relationship',true FROM people`, count)
	if err != nil {
		t.Fatal(err)
	}
}

func TestDiscoveryCursorAfterPassAndReconsider(t *testing.T) {
	a, mail := fixture(t)
	session, _, _ := datingMember(t, a, mail, "viewer@example.test", "woman", []string{"man"})
	discoveryFixtures(t, a, 42)
	const path = "/api/v1/discovery"
	expect(t, request(t, a, "GET", path+"?cursor=invalid", session, nil), 400)
	readAll := func(passBoundary bool) {
		seen := map[string]bool{}
		url := path
		for n, want := range []int{20, 20, 2} {
			page := expect(t, request(t, a, "GET", url, session, nil), 200)
			cards := page["items"].([]any)
			if len(cards) != want {
				t.Fatalf("page %d: got %d, want %d", n, len(cards), want)
			}
			for _, card := range cards {
				id := card.(map[string]any)["id"].(string)
				if seen[id] {
					t.Fatalf("duplicate card %s", id)
				}
				seen[id] = true
			}
			if n == 2 {
				if page["next_cursor"] != nil {
					t.Fatal("unexpected cursor on last page")
				}
				break
			}
			cursor := page["next_cursor"].(string)
			if passBoundary && n == 0 {
				expect(t, request(t, a, "POST", "/api/v1/dating-actions", session, map[string]string{
					"target_id": cards[19].(map[string]any)["id"].(string), "action": "pass",
				}), 200)
			}
			url = path + "?cursor=" + cursor
		}
	}
	readAll(true)
	expect(t, request(t, a, "DELETE", "/api/v1/me/passes", session, nil), 204)
	readAll(false)
}

func TestReconsiderRestoresOnlyEligiblePasses(t *testing.T) {
	a, mail := fixture(t)
	session, viewer, _ := datingMember(t, a, mail, "viewer@example.test", "woman", []string{"man"})
	discoveryFixtures(t, a, 12)
	// Card 1 is passed, card 2 is undecided. All remaining cards are excluded.
	for i, query := range []string{
		`INSERT INTO dating_actions SELECT $1,id,'pass',now() FROM users WHERE email=$2`,
		"",
		`INSERT INTO dating_actions SELECT $1,id,'like',now() FROM users WHERE email=$2`,
		`UPDATE dating_profiles SET discoverable=false WHERE user_id=(SELECT id FROM users WHERE email=$2)`,
		`UPDATE dating_profiles SET interested_in=ARRAY['man'] WHERE user_id=(SELECT id FROM users WHERE email=$2)`,
		`UPDATE dating_profiles SET min_age=39 WHERE user_id=(SELECT id FROM users WHERE email=$2)`,
		`DELETE FROM media WHERE owner_id=(SELECT id FROM users WHERE email=$2)`,
		`INSERT INTO blocks(actor_id,target_id) SELECT id,$1 FROM users WHERE email=$2`,
		`INSERT INTO blocks(actor_id,target_id) SELECT $1,id FROM users WHERE email=$2`,
		`INSERT INTO matches(user_low,user_high,status) SELECT least(id,$1),greatest(id,$1),'ended' FROM users WHERE email=$2`,
		`INSERT INTO matches(user_low,user_high) SELECT least(id,$1),greatest(id,$1) FROM users WHERE email=$2`,
		`UPDATE users SET status='suspended' WHERE email=$2`,
	} {
		if query == "" {
			continue
		}
		_, err := a.DB.Exec(context.Background(), "WITH viewer AS (SELECT $1::uuid) "+query, viewer, fmt.Sprintf("card%d@example.test", i+1))
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := len(items(t, a, "/discovery", session)); got != 1 {
		t.Fatalf("before reset: %d", got)
	}
	expect(t, request(t, a, "DELETE", "/api/v1/me/passes", session, nil), 204)
	got := items(t, a, "/discovery", session)
	if len(got) != 2 {
		t.Fatalf("after reset: %d", len(got))
	}
	for _, card := range got {
		name := card.(map[string]any)["display_name"]
		if name != "card1" && name != "card2" {
			t.Fatalf("ineligible card: %v", name)
		}
	}
}
