package services

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestCursor(t *testing.T) {
	const id = "625f3a34-098d-4c57-ae25-f8d3e4251f79"
	const created = "2026-03-01T12:15:00.123456Z"
	encode := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	date, key, err := cursor("")
	if err != nil || date != "9999-12-31T23:59:59Z" || key != "ffffffff-ffff-ffff-ffff-ffffffffffff" {
		t.Fatalf("first page cursor %q %q %v", date, key, err)
	}
	date, key, err = cursor(encode(created + "|" + id))
	if err != nil || date != created || key != id {
		t.Fatalf("next page cursor %q %q %v", date, key, err)
	}
	for _, raw := range []string{"!", strings.Repeat("a", 201), encode(created), encode(created + "|bad"), encode("bad|" + id)} {
		if _, _, err := cursor(raw); !errors.Is(err, Bad("Invalid page cursor.")) {
			t.Errorf("cursor(%q) error = %v", raw, err)
		}
	}
}
