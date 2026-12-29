package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type TrustController struct {
	Service *services.TrustService
}

func (c *TrustController) InitTrustControllerRoutes(router *gin.RouterGroup) {
	blocks := router.Group("/me/blocks")
	blocks.GET("", c.Blocks())
	blocks.PUT("/:id", c.Block())
	blocks.DELETE("/:id", c.Unblock())
	router.POST("/reports", c.Report())
	router.GET("/me/reports", c.Reports())
	admin := router.Group("/admin")
	admin.POST("/step-up", c.StepUp())
	admin.GET("/reports", c.AdminReports())
	admin.PATCH("/reports/:id", c.ResolveReport())
}

func (c *TrustController) Blocks() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Blocks(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *TrustController) Reports() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.Reports(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *TrustController) Block() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Block(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *TrustController) Unblock() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.Unblock(ctx.Request.Context(), who(ctx), ctx.Param("id")); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}

func (c *TrustController) Report() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var in models.ReportInput
		if err := decode(ctx.Writer, ctx.Request, &in); err != nil {
			fail(ctx, err)
			return
		}
		id, err := c.Service.Report(ctx.Request.Context(), who(ctx), in)
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusCreated, gin.H{"id": id})
	}
}

func (c *TrustController) StepUp() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.StepUp(ctx.Request.Context(), who(ctx), jsonBody[models.StepUpInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, gin.H{"verified": true})
	}
}

func (c *TrustController) AdminReports() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data, err := c.Service.AdminReports(ctx.Request.Context(), who(ctx))
		if err != nil {
			fail(ctx, err)
			return
		}
		writeJSON(ctx, http.StatusOK, data)
	}
}

func (c *TrustController) ResolveReport() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := c.Service.ResolveReport(ctx.Request.Context(), who(ctx), ctx.Param("id"), jsonBody[models.ResolveReportInput](ctx)); err != nil {
			fail(ctx, err)
			return
		}
		ctx.Status(http.StatusNoContent)
	}
}
