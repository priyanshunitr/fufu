package models

type SentMessage struct {
	ID      string `json:"id"`
	MatchID string `json:"match_id"`
}

type SendMessageInput struct {
	Body     string `json:"body"`
	ClientID string `json:"client_id"`
}

type ReadMessagesInput struct {
	MessageID string `json:"message_id"`
}

type NotificationPreferencesInput struct {
	Community bool `json:"community"`
	Dating    bool `json:"dating"`
}
