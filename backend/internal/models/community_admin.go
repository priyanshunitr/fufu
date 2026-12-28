package models

type CommunityInput struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Rules       string `json:"rules"`
	Status      string `json:"status"`
}
