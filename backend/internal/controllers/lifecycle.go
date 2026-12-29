package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type LifecycleController struct {
	Service *services.LifecycleService
}

func (c *LifecycleController) InitLifecycleControllerRoutes(public, signedIn, adult *gin.RouterGroup) {
	public.POST("/support/appeals", c.Appeal())
	signedIn.DELETE("/me", c.DeleteAccount())
	signedIn.POST("/support/tickets", c.SupportTicket())
	signedIn.GET("/me/support", c.MySupport())
	support := adult.Group("/admin/support")
	support.GET("", c.AdminSupport())
	support.PATCH("/:id", c.ResolveSupport())
}

func (c *LifecycleController) MySupport() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.MySupport(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *LifecycleController) AdminSupport() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.AdminSupport(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *LifecycleController) DeleteAccount() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.DeleteAccountInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		if err := c.Service.DeleteAccount(ctx.Request.Context(), who(ctx), in); err != nil {
			fail(ctx, err)
			return
		}
		setCookie(ctx, "", -1, c.Service.Options.SecureCookies)
		writeJSON(ctx, http.StatusAccepted, gin.H{"message": "Your account is hidden and signed out. Cleanup is queued."})
	}
}

func (c *LifecycleController) SupportTicket() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.SupportInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		id, err := c.Service.SupportTicket(ctx.Request.Context(), who(ctx), in)
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusCreated, gin.H{"id": id})
	}
}

func (c *LifecycleController) Appeal() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Appeal(ctx.Request.Context(), remoteIP(ctx.Request), jsonBody[models.SupportInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusAccepted, gin.H{"message": "Appeal received for local review. This does not change account access."})
	}
}

func (c *LifecycleController) ResolveSupport() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.ResolveSupport(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.ResolveSupportInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
