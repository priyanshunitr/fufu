// Package routes declares the method, path and access policy for each endpoint.
package routes

import (
	"net/http"

	"fufu/backend/internal/controllers"
)

func New(c *controllers.Controller, localSignIn, passwordSignIn bool) *http.ServeMux {
	mux := http.NewServeMux()
	register := func(pattern string, access controllers.Access, fn controllers.Endpoint) {
		mux.HandleFunc(pattern, c.Wrap(pattern, access, fn))
	}

	// Accounts
	register("GET /api/v1/auth/options", controllers.Public, c.AuthOptions)
	if localSignIn && !passwordSignIn {
		register("POST /api/v1/auth/local-sign-in", controllers.Public, c.LocalSignIn)
	}
	if passwordSignIn {
		register("POST /api/v1/auth/register", controllers.Public, c.RegisterPassword)
		register("POST /api/v1/auth/password-sign-in", controllers.Public, c.PasswordSignIn)
		register("PUT /api/v1/me/password", controllers.SignedIn, c.ChangePassword)
	} else {
		register("POST /api/v1/auth/request-code", controllers.Public, c.RequestCode)
		register("POST /api/v1/auth/verify-code", controllers.Public, c.VerifyCode)
	}
	register("GET /api/v1/me", controllers.SignedIn, c.Me)
	register("POST /api/v1/me/onboarding", controllers.SignedIn, c.Onboard)
	register("PATCH /api/v1/me/community-profile", controllers.Adult, c.UpdateCommunityProfile)
	register("POST /api/v1/auth/logout", controllers.SignedIn, c.Logout)
	register("GET /api/v1/me/sessions", controllers.SignedIn, c.Sessions)
	register("DELETE /api/v1/me/sessions/{id}", controllers.SignedIn, c.RevokeSession)
	register("GET /api/v1/interests", controllers.SignedIn, c.Interests)

	// Trust
	register("GET /api/v1/me/blocks", controllers.Adult, c.Blocks)
	register("PUT /api/v1/me/blocks/{id}", controllers.Adult, c.Block)
	register("DELETE /api/v1/me/blocks/{id}", controllers.Adult, c.Unblock)
	register("POST /api/v1/reports", controllers.Adult, c.Report)
	register("GET /api/v1/me/reports", controllers.Adult, c.Reports)
	register("POST /api/v1/admin/step-up", controllers.Adult, c.StepUp)
	register("GET /api/v1/admin/reports", controllers.Adult, c.AdminReports)
	register("PATCH /api/v1/admin/reports/{id}", controllers.Adult, c.ResolveReport)

	// Media
	register("POST /api/v1/me/photos", controllers.Adult, c.UploadPhoto)
	register("GET /api/v1/me/photos", controllers.Adult, c.Photos)
	register("GET /api/v1/media/{id}", controllers.Adult, c.GetPhoto)
	register("DELETE /api/v1/me/photos/{id}", controllers.Adult, c.DeletePhoto)

	// Community
	register("GET /api/v1/communities", controllers.Adult, c.Communities)
	register("GET /api/v1/communities/{id}", controllers.Adult, c.Community)
	register("PUT /api/v1/communities/{id}/membership", controllers.Adult, c.Join)
	register("DELETE /api/v1/communities/{id}/membership", controllers.Adult, c.Leave)
	register("GET /api/v1/feed", controllers.Adult, c.Feed)
	register("GET /api/v1/communities/{id}/posts", controllers.Adult, c.CommunityPosts)
	register("POST /api/v1/communities/{id}/posts", controllers.Adult, c.CreatePost)
	register("GET /api/v1/posts/{id}", controllers.Adult, c.Post)
	register("PATCH /api/v1/posts/{id}", controllers.Adult, c.EditPost)
	register("DELETE /api/v1/posts/{id}", controllers.Adult, c.DeletePost)
	register("PUT /api/v1/posts/{id}/reaction", controllers.Adult, c.React)
	register("DELETE /api/v1/posts/{id}/reaction", controllers.Adult, c.Unreact)
	register("GET /api/v1/posts/{id}/comments", controllers.Adult, c.Comments)
	register("POST /api/v1/posts/{id}/comments", controllers.Adult, c.CreateComment)
	register("PATCH /api/v1/comments/{id}", controllers.Adult, c.EditComment)
	register("DELETE /api/v1/comments/{id}", controllers.Adult, c.DeleteComment)
	register("GET /api/v1/me/posts", controllers.Adult, c.OwnPosts)
	register("GET /api/v1/me/comments", controllers.Adult, c.OwnComments)
	register("GET /api/v1/notifications", controllers.Adult, c.Notifications)
	register("PUT /api/v1/notifications/{id}/read", controllers.Adult, c.ReadNotification)
	register("POST /api/v1/admin/communities", controllers.Adult, c.CreateCommunity)
	register("PATCH /api/v1/admin/communities/{id}", controllers.Adult, c.EditCommunity)

	// Dating
	register("GET /api/v1/me/dating-profile", controllers.Adult, c.OwnDating)
	register("PUT /api/v1/me/dating-profile", controllers.Adult, c.SaveDating)
	register("DELETE /api/v1/me/dating-profile/discovery", controllers.Adult, c.PauseDiscovery)
	register("GET /api/v1/discovery", controllers.Adult, c.Discovery)
	register("DELETE /api/v1/me/passes", controllers.Adult, c.ResetPasses)
	register("GET /api/v1/dating-profiles/{id}", controllers.Adult, c.DatingProfile)
	register("POST /api/v1/dating-actions", controllers.Adult, c.DatingAction)
	register("GET /api/v1/matches", controllers.Adult, c.Matches)
	register("DELETE /api/v1/matches/{id}", controllers.Adult, c.Unmatch)

	// Chat
	register("GET /api/v1/matches/{id}", controllers.Adult, c.MatchDetail)
	register("GET /api/v1/matches/{id}/messages", controllers.Adult, c.Messages)
	register("POST /api/v1/matches/{id}/messages", controllers.Adult, c.SendMessage)
	register("PUT /api/v1/matches/{id}/read", controllers.Adult, c.ReadMessages)
	register("DELETE /api/v1/matches/{id}/inbox", controllers.Adult, c.HideConversation)
	register("GET /api/v1/me/notification-preferences", controllers.Adult, c.GetNotificationPreferences)
	register("PUT /api/v1/me/notification-preferences", controllers.Adult, c.NotificationPreferences)

	// Lifecycle
	register("DELETE /api/v1/me", controllers.SignedIn, c.DeleteAccount)
	register("POST /api/v1/support/tickets", controllers.SignedIn, c.SupportTicket)
	register("POST /api/v1/support/appeals", controllers.Public, c.Appeal)
	register("GET /api/v1/me/support", controllers.SignedIn, c.MySupport)
	register("GET /api/v1/admin/support", controllers.Adult, c.AdminSupport)
	register("PATCH /api/v1/admin/support/{id}", controllers.Adult, c.ResolveSupport)

	// Operations
	register("GET /api/v1/admin/overview", controllers.Adult, c.Overview)
	register("GET /api/v1/admin/actions", controllers.Adult, c.ModerationActions)

	return mux
}
