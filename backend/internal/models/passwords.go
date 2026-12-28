package models

type PasswordInput struct{ Email, Password, Client string }

type ChangePasswordInput struct {
	Current string `json:"current_password"`
	New     string `json:"new_password"`
}
