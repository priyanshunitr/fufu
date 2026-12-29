package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type PasswordController struct {
	Service *services.PasswordService
}

func (c *PasswordController) InitPasswordControllerRoutes(public, signedIn *gin.RouterGroup) {
	auth := public.Group("/auth")
	auth.POST("/register", c.RegisterPassword())
	auth.POST("/password-sign-in", c.PasswordSignIn())
	signedIn.PUT("/me/password", c.ChangePassword())
}

func (c *PasswordController) RegisterPassword() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session, err := c.Service.RegisterPassword(ctx.Request.Context(), remoteIP(ctx.Request), ctx.Request.UserAgent(), jsonBody[models.PasswordInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		sendSession(ctx, session, c.Service.Options.SecureCookies)
	}
}

func (c *PasswordController) PasswordSignIn() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session, err := c.Service.PasswordSignIn(ctx.Request.Context(), remoteIP(ctx.Request), ctx.Request.UserAgent(), jsonBody[models.PasswordInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		sendSession(ctx, session, c.Service.Options.SecureCookies)
	}
}

func (c *PasswordController) ChangePassword() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.ChangePassword(ctx.Request.Context(), who(ctx), jsonBody[models.ChangePasswordInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
