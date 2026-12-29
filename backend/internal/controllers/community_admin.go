package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type CommunityAdminController struct {
	Service *services.CommunityAdminService
}

func (c *CommunityAdminController) InitCommunityAdminControllerRoutes(router *gin.RouterGroup) {
	communities := router.Group("/admin/communities")
	communities.POST("", c.CreateCommunity())
	communities.PATCH("/:id", c.EditCommunity())
}

func (c *CommunityAdminController) CreateCommunity() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := c.Service.CreateCommunity(ctx.Request.Context(), who(ctx), jsonBody[models.CommunityInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusCreated, gin.H{"id": id})
	}
}

func (c *CommunityAdminController) EditCommunity() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.EditCommunity(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.CommunityInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
