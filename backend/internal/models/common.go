// Package models defines the data shared across application layers.
package models

import "encoding/json"

type Identity struct {
	ID, SessionID, Role, CSRF string
	Adult, Elevated           bool
}

// Page retains the JSON projections used by the clients, including empty lists.
type Page struct {
	Items      []json.RawMessage `json:"items"`
	NextCursor *string           `json:"next_cursor"`
}
