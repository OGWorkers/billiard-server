package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRatingRoutes(api *gin.RouterGroup, h *handler.PlayerStatsHandler) {
	ratings := api.Group("/ratings")
	ratings.GET("/top", h.GetTop)
}
