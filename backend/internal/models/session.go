package models

// Session is returned only to the controller, which chooses cookie or bearer delivery.
type Session struct {
	Client string
	Token  string
	CSRF   string
}
