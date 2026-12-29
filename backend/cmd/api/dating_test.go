package main

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"fufu/backend/internal/models"
)

func datingMember(t *testing.T, a *testAPI, m *fakeMail, email, gender string, interested []string) (string, string, string) {
	t.Helper()
	session, id := member(t, a, m, email, "Test Person")
	var photo string
	err := a.DB.QueryRow(context.Background(), `INSERT INTO media(owner_id,file_key) VALUES($1,$2) RETURNING id`, id, id+".jpg").Scan(&photo)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(a.Options.MediaDir, id+".jpg"), []byte("synthetic-photo"), 0600); err != nil {
		t.Fatal(err)
	}
	expect(t, request(t, a, "PUT", "/api/v1/me/dating-profile", session, models.DatingInput{Bio: "A synthetic dating profile", Gender: gender, InterestedIn: interested, MinAge: 18, MaxAge: 40, Intention: "relationship", Discoverable: true}), 204)
	return session, id, photo
}
func TestReciprocalDiscoveryPrivateFieldsAndPause(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, _ := datingMember(t, a, m, "alice@example.test", "woman", []string{"man"})
	bob, bobID, photo := datingMember(t, a, m, "bob@example.test", "man", []string{"woman"})
	outsider, _ := member(t, a, m, "other@example.test", "Community Only")
	profiles := items(t, a, "/discovery", alice)
	if len(profiles) != 1 {
		t.Fatalf("wanted one reciprocal profile: %v", profiles)
	}
	p := profiles[0].(map[string]any)
	for _, key := range []string{"email", "birth_date", "interested_in", "min_age", "max_age"} {
		if _, ok := p[key]; ok {
			t.Fatalf("private field leaked: %s", key)
		}
	}
	expect(t, request(t, a, "GET", "/api/v1/media/"+photo, outsider, nil), 404)
	expect(t, request(t, a, "GET", "/api/v1/media/"+photo, alice, nil), 200)
	expect(t, request(t, a, "DELETE", "/api/v1/me/dating-profile/discovery", bob, nil), 204)
	if len(items(t, a, "/discovery", alice)) != 0 {
		t.Fatal("paused profile visible")
	}
	expect(t, request(t, a, "GET", "/api/v1/dating-profiles/"+bobID, alice, nil), 404)
	expect(t, request(t, a, "GET", "/api/v1/media/"+photo, alice, nil), 404)
	expect(t, request(t, a, "PUT", "/api/v1/me/dating-profile", bob, models.DatingInput{Bio: "A synthetic profile", Gender: "man", InterestedIn: []string{"man"}, MinAge: 18, MaxAge: 40, Intention: "relationship", Discoverable: true}), 204)
	if len(items(t, a, "/discovery", alice)) != 0 {
		t.Fatal("nonreciprocal gender shown")
	}
	_ = aliceID
}
func TestConcurrentLikesSingleMatchAndUnmatch(t *testing.T) {
	a, m := fixture(t)
	alice, aliceID, _ := datingMember(t, a, m, "alice@example.test", "woman", []string{"man"})
	bob, bobID, photo := datingMember(t, a, m, "bob@example.test", "man", []string{"woman"})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			session, target := alice, bobID
			if i%2 == 1 {
				session, target = bob, aliceID
			}
			expect(t, request(t, a, "POST", "/api/v1/dating-actions", session, map[string]string{"target_id": target, "action": "like"}), 200)
		}(i)
	}
	wg.Wait()
	var count int
	if err := a.DB.QueryRow(context.Background(), `SELECT count(*) FROM matches`).Scan(&count); err != nil || count != 1 {
		t.Fatal("duplicate/missing match", count, err)
	}
	if len(items(t, a, "/notifications", alice)) != 1 || len(items(t, a, "/notifications", bob)) != 1 {
		t.Fatal("duplicate/missing match notification")
	}
	matches := items(t, a, "/matches", alice)
	id := matches[0].(map[string]any)["id"].(string)
	expect(t, request(t, a, "DELETE", "/api/v1/me/dating-profile/discovery", bob, nil), 204)
	expect(t, request(t, a, "GET", "/api/v1/media/"+photo, alice, nil), 200)
	expect(t, request(t, a, "DELETE", "/api/v1/matches/"+id, alice, nil), 204)
	expect(t, request(t, a, "GET", "/api/v1/media/"+photo, alice, nil), 404)
	expect(t, request(t, a, "POST", "/api/v1/dating-actions", bob, map[string]string{"target_id": aliceID, "action": "like"}), 404)
}
