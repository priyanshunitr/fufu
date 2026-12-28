package models

type RequestCodeInput struct {
	Email string `json:"email"`
}

type VerifyCodeInput struct {
	Email  string `json:"email"`
	Code   string `json:"code"`
	Client string `json:"client"`
}

type LocalSignInInput struct {
	Email  string `json:"email"`
	Client string `json:"client"`
}

type OnboardInput struct {
	DisplayName string `json:"display_name"`
	BirthDate   string `json:"birth_date"`
	AcceptRules bool   `json:"accept_rules"`
}

type UpdateCommunityProfileInput struct {
	DisplayName string   `json:"display_name"`
	Bio         string   `json:"bio"`
	Interests   []string `json:"interests"`
}
