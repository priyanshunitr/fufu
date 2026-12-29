package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/services"
)

type OperationsController struct {
	Service *services.OperationsService
}

func (c *OperationsController) InitOperationsControllerRoutes(router *gin.RouterGroup) {
	admin := router.Group("/admin")
	admin.GET("/overview", c.Overview())
	admin.GET("/actions", c.ModerationActions())
}

func (c *OperationsController) Overview() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Overview(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *OperationsController) ModerationActions() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.ModerationActions(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}
