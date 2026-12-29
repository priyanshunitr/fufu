package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type AccountController struct {
	Service *services.AccountService
}

func (c *AccountController) InitAccountControllerRoutes(public, signedIn, adult *gin.RouterGroup) {
	auth := public.Group("/auth")
	auth.GET("/options", c.AuthOptions())
	mode := c.Service.AuthMode()
	if mode == "local" {
		auth.POST("/local-sign-in", c.LocalSignIn())
	}
	if mode != "password" {
		auth.POST("/request-code", c.RequestCode())
		auth.POST("/verify-code", c.VerifyCode())
	}
	signedIn.POST("/auth/logout", c.Logout())
	signedIn.GET("/interests", c.Interests())
	me := signedIn.Group("/me")
	me.GET("", c.Me())
	me.POST("/onboarding", c.Onboard())
	me.GET("/sessions", c.Sessions())
	me.DELETE("/sessions/:id", c.RevokeSession())
	adult.PATCH("/me/community-profile", c.UpdateCommunityProfile())
}

func (c *AccountController) AuthOptions() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		mode := c.Service.AuthMode()
		writeJSON(ctx, http.StatusOK, gin.H{"mode": mode, "email_code_required": mode == "email_code"})
	}
}

func (c *AccountController) Interests() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Interests(ctx.Request.Context())
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *AccountController) RequestCode() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.RequestCode(ctx.Request.Context(), remoteIP(ctx.Request), jsonBody[models.RequestCodeInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusAccepted, gin.H{"message": "If this address can receive mail, a sign-in code has been sent. Wait 60 seconds before requesting another."})
	}
}

func (c *AccountController) VerifyCode() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session, err := c.Service.VerifyCode(ctx.Request.Context(), remoteIP(ctx.Request), ctx.Request.UserAgent(), jsonBody[models.VerifyCodeInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		sendSession(ctx, session, c.Service.Options.SecureCookies)
	}
}

func (c *AccountController) LocalSignIn() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session, err := c.Service.LocalSignIn(ctx.Request.Context(), remoteIP(ctx.Request), ctx.Request.UserAgent(), jsonBody[models.LocalSignInInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		sendSession(ctx, session, c.Service.Options.SecureCookies)
	}
}

func (c *AccountController) Me() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Me(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *AccountController) Onboard() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.OnboardInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		data, err := c.Service.Onboard(ctx.Request.Context(), who(ctx), in)
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *AccountController) UpdateCommunityProfile() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.UpdateCommunityProfileInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		data, err := c.Service.UpdateCommunityProfile(ctx.Request.Context(), who(ctx), in)
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *AccountController) Logout() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Logout(ctx.Request.Context(), who(ctx)); err != nil {
			fail(ctx, err)
			return
		}
		setCookie(ctx, "", -1, c.Service.Options.SecureCookies)
		ctx.Status(http.StatusNoContent)
	}
}

func (c *AccountController) Sessions() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Sessions(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *AccountController) RevokeSession() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.RevokeSession(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
