package models

type CreateCommentInput struct {
	Body     string `json:"body"`
	ParentID string `json:"parent_id"`
	ClientID string `json:"client_id"`
}

type EditCommentInput struct {
	Body string `json:"body"`
}
