package models

type DatingInput struct {
	Bio             string   `json:"bio"`
	Prompt          string   `json:"prompt"`
	Gender          string   `json:"gender"`
	InterestedIn    []string `json:"interested_in"`
	MinAge          int      `json:"min_age"`
	MaxAge          int      `json:"max_age"`
	Intention       string   `json:"intention"`
	Discoverable    bool     `json:"discoverable"`
	ShowCommunities bool     `json:"show_communities"`
}

type DatingActionInput struct {
	TargetID string `json:"target_id"`
	Action   string `json:"action"`
}
