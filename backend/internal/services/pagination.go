package services

import (
	"encoding/base64"
	"strings"
	"time"
)

func cursor(raw string) (string, string, error) {
	if raw == "" {
		return "9999-12-31T23:59:59Z", "ffffffff-ffff-ffff-ffff-ffffffffffff", nil
	}
	if len(raw) > 200 {
		return "", "", Bad("Invalid page cursor.")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", "", Bad("Invalid page cursor.")
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 2 || !validID(parts[1]) {
		return "", "", Bad("Invalid page cursor.")
	}
	if _, err = time.Parse(time.RFC3339Nano, parts[0]); err != nil {
		return "", "", Bad("Invalid page cursor.")
	}
	return parts[0], parts[1], nil
}
