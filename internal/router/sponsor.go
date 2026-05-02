package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterSponsorRoutes(api *gin.RouterGroup, h *handler.SponsorHandler) {
	sponsors := api.Group("/sponsors")
	sponsors.GET("", h.GetAll)
	sponsors.GET("/:id", h.GetByID)
}
