package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterSiteContactRoutes(api *gin.RouterGroup, h *handler.SiteContactHandler) {
	api.GET("/site-contact", h.GetPublic)
}
