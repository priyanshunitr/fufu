package models

type ReportInput struct {
	UserID    string `json:"user_id"`
	PostID    string `json:"post_id"`
	CommentID string `json:"comment_id"`
	MessageID string `json:"message_id"`
	Category  string `json:"category"`
	Details   string `json:"details"`
}

type StepUpInput struct {
	Code string `json:"code"`
}

type ResolveReportInput struct {
	Action string `json:"action"`
	Note   string `json:"note"`
}
