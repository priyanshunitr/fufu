package models

type SupportInput struct {
	Email    string `json:"email"`
	Category string `json:"category"`
	Body     string `json:"body"`
}

type DeleteAccountInput struct {
	Code         string `json:"code"`
	Password     string `json:"password"`
	Confirmation string `json:"confirmation"`
}

type ResolveSupportInput struct {
	Response       string `json:"response"`
	RestoreAccount bool   `json:"restore_account"`
}
