package controllers

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/services"
)

type MediaController struct {
	Service *services.MediaService
}

func (c *MediaController) InitMediaControllerRoutes(router *gin.RouterGroup) {
	photos := router.Group("/me/photos")
	photos.GET("", c.Photos())
	photos.POST("", c.UploadPhoto())
	photos.DELETE("/:id", c.DeletePhoto())
	router.GET("/media/:id", c.GetPhoto())
}

func (c *MediaController) Photos() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Photos(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *MediaController) UploadPhoto() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		r := ctx.Request
		r.Body = http.MaxBytesReader(ctx.Writer, r.Body, 6<<20)
		if err := r.ParseMultipartForm(6 << 20); err != nil {
			fail(ctx, services.Bad("Choose a JPEG or PNG smaller than 6 MB."))
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, _, err := r.FormFile("photo")
		if err != nil {
			fail(ctx, services.Bad("Choose a photo."))
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			fail(ctx, services.Bad("Could not read this photo."))
			return
		}

		id, err := c.Service.UploadPhoto(ctx.Request.Context(), who(ctx), data)
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusCreated, gin.H{"id": id})
	}
}

func (c *MediaController) GetPhoto() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		f, err := c.Service.GetPhoto(ctx.Request.Context(), who(ctx), ctx.Param("id"))
		if err != nil {
			fail(ctx, err)
			return
		}
		defer f.Close()
		ctx.Header("Content-Type", "image/jpeg")
		ctx.Header("Cache-Control", "private, no-store")
		_, err = io.Copy(ctx.Writer, f)
		if err != nil {
			// Headers/body may already be sent. Do not append a JSON error to a JPEG.
			slog.Warn("Photo stream interrupted")
		}
	}
}

func (c *MediaController) DeletePhoto() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.DeletePhoto(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
