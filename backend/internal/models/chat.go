package models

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
