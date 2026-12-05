package app

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func cursor(r *http.Request) (string, string, error) {
	raw := r.URL.Query().Get("cursor")
	if raw == "" {
		return "9999-12-31T23:59:59Z", "ffffffff-ffff-ffff-ffff-ffffffffffff", nil
	}
	if len(raw) > 200 {
		return "", "", bad("Invalid page cursor.")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", "", bad("Invalid page cursor.")
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 2 || !validID(parts[1]) {
		return "", "", bad("Invalid page cursor.")
	}
	if _, err = time.Parse(time.RFC3339Nano, parts[0]); err != nil {
		return "", "", bad("Invalid page cursor.")
	}
	return parts[0], parts[1], nil
}
func (a *App) page(w http.ResponseWriter, r *http.Request, query string, args ...any) error {
	rows, err := a.DB.Query(r.Context(), query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var item json.RawMessage
		if err = rows.Scan(&item); err != nil {
			return err
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	var next any
	if len(items) > 30 {
		items = items[:30]
		var last struct {
			ID      string `json:"id"`
			Created string `json:"created_at"`
		}
		if err = json.Unmarshal(items[29], &last); err != nil {
			return err
		}
		next = base64.RawURLEncoding.EncodeToString([]byte(last.Created + "|" + last.ID))
	}
	write(w, 200, map[string]any{"items": items, "next_cursor": next})
	return nil
}
