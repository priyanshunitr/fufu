package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type CommentController struct {
	Service *services.CommentService
}

func (c *CommentController) InitCommentControllerRoutes(router *gin.RouterGroup) {
	comments := router.Group("/posts/:id/comments")
	comments.GET("", c.Comments())
	comments.POST("", c.CreateComment())
	router.PATCH("/comments/:id", c.EditComment())
	router.DELETE("/comments/:id", c.DeleteComment())
	router.GET("/me/comments", c.OwnComments())
	router.GET("/notifications", c.Notifications())
	router.PUT("/notifications/:id/read", c.ReadNotification())
}

func (c *CommentController) Comments() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Comments(ctx.Request.Context(), who(ctx), ctx.Param("id"), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommentController) OwnComments() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.OwnComments(ctx.Request.Context(), who(ctx), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommentController) CreateComment() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := c.Service.CreateComment(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.CreateCommentInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusCreated, gin.H{"id": id})
	}
}

func (c *CommentController) EditComment() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.EditComment(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.EditCommentInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *CommentController) DeleteComment() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.DeleteComment(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *CommentController) Notifications() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Notifications(ctx.Request.Context(), who(ctx), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommentController) ReadNotification() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.ReadNotification(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
