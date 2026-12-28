package models

type CreatePostInput struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	ClientID string `json:"client_id"`
}

type EditPostInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
