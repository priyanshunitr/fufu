package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type ChatController struct {
	Service *services.ChatService
}

func (c *ChatController) InitChatControllerRoutes(router *gin.RouterGroup) {
	match := router.Group("/matches/:id")
	match.GET("", c.MatchDetail())
	match.GET("/messages", c.Messages())
	match.POST("/messages", c.SendMessage(false))
	router.POST("/me/likes/:id/message", c.SendMessage(true))
	match.PUT("/read", c.ReadMessages())
	match.DELETE("/inbox", c.HideConversation())
	router.GET("/me/notification-preferences", c.GetNotificationPreferences())
	router.PUT("/me/notification-preferences", c.NotificationPreferences())
}

func (c *ChatController) GetNotificationPreferences() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.GetNotificationPreferences(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *ChatController) MatchDetail() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.MatchDetail(ctx.Request.Context(), who(ctx), ctx.Param("id"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *ChatController) Messages() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Messages(ctx.Request.Context(), who(ctx), ctx.Param("id"), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *ChatController) SendMessage(introduction bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		result, err := c.Service.SendMessage(ctx.Request.Context(), who(ctx), ctx.Param("id"), introduction, jsonBody[models.SendMessageInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		if introduction {
			writeJSON(ctx, http.StatusCreated, result)
			return
		}
		writeJSON(ctx, http.StatusCreated, gin.H{"id": result.ID})
	}
}

func (c *ChatController) ReadMessages() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.ReadMessages(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.ReadMessagesInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *ChatController) HideConversation() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.HideConversation(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *ChatController) NotificationPreferences() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.NotificationPreferencesInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		if err := c.Service.NotificationPreferences(ctx.Request.Context(), who(ctx), in); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
