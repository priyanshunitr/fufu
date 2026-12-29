package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type CommunityController struct {
	Service *services.CommunityService
}

func (c *CommunityController) InitCommunityControllerRoutes(router *gin.RouterGroup) {
	communities := router.Group("/communities")
	communities.GET("", c.Communities())
	communities.GET("/:id", c.Community())
	communities.PUT("/:id/membership", c.Join())
	communities.DELETE("/:id/membership", c.Leave())
	communities.GET("/:id/posts", c.CommunityPosts())
	communities.POST("/:id/posts", c.CreatePost())

	router.GET("/feed", c.Feed())
	router.GET("/me/posts", c.OwnPosts())
	post := router.Group("/posts/:id")
	post.GET("", c.Post())
	post.PATCH("", c.EditPost())
	post.DELETE("", c.DeletePost())
	post.PUT("/reaction", c.React())
	post.DELETE("/reaction", c.Unreact())
}

func (c *CommunityController) Communities() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Communities(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommunityController) Community() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Community(ctx.Request.Context(), who(ctx), ctx.Param("id"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommunityController) Join() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Join(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *CommunityController) Leave() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Leave(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *CommunityController) Feed() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Feed(ctx.Request.Context(), who(ctx), ctx.Query("cursor"), ctx.Query("community_id"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommunityController) CommunityPosts() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.CommunityPosts(ctx.Request.Context(), who(ctx), ctx.Param("id"), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommunityController) Post() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Post(ctx.Request.Context(), who(ctx), ctx.Param("id"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommunityController) OwnPosts() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.OwnPosts(ctx.Request.Context(), who(ctx), ctx.Query("cursor"))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *CommunityController) CreatePost() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := c.Service.CreatePost(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.CreatePostInput](ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusCreated, gin.H{"id": id})
	}
}

func (c *CommunityController) EditPost() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.EditPost(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.EditPostInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *CommunityController) DeletePost() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.DeletePost(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *CommunityController) React() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.React(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *CommunityController) Unreact() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Unreact(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
