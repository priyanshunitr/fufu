package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type DatingController struct {
	Service *services.DatingService
}

func (c *DatingController) InitDatingControllerRoutes(router *gin.RouterGroup) {
	profile := router.Group("/me/dating-profile")
	profile.GET("", c.OwnDating())
	profile.PUT("", c.SaveDating())
	profile.DELETE("/discovery", c.PauseDiscovery())
	router.DELETE("/me/passes", c.ResetPasses())
	router.GET("/me/likes", c.Likes())
	router.DELETE("/me/likes/:id", c.UndoLike())
	router.GET("/discovery", c.Discovery())
	router.GET("/dating-profiles/:id", c.DatingProfile())
	router.POST("/dating-actions", c.DatingAction())
	router.GET("/matches", c.Matches())
	router.DELETE("/matches/:id", c.Unmatch())
}

func (c *DatingController) Likes() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Likes(ctx.Request.Context(), who(ctx), ctx.DefaultQuery("filter", "sent"), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *DatingController) UndoLike() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.UndoLike(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *DatingController) PauseDiscovery() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.PauseDiscovery(ctx.Request.Context(), who(ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *DatingController) ResetPasses() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.ResetPasses(ctx.Request.Context(), who(ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *DatingController) OwnDating() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.OwnDating(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *DatingController) SaveDating() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.DatingInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		if err := c.Service.SaveDating(ctx.Request.Context(), who(ctx), in); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *DatingController) Discovery() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Discovery(ctx.Request.Context(), who(ctx), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *DatingController) DatingProfile() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.DatingProfile(ctx.Request.Context(), who(ctx), ctx.Param("id"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *DatingController) DatingAction() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.DatingActionInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		matchID, err := c.Service.DatingAction(ctx.Request.Context(), who(ctx), in)
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, gin.H{"match_id": matchID})
	}
}

func (c *DatingController) Matches() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Matches(ctx.Request.Context(), who(ctx), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *DatingController) Unmatch() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Unmatch(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
