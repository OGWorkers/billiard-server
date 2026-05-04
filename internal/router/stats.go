package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterStatsRoutes(api *gin.RouterGroup, h *handler.StatsHandler) {
	stats := api.Group("/stats")
	{
		stats.GET("", h.Get)
	}
}
