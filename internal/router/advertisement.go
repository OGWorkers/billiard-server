package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterAdvertisementRoutes(api *gin.RouterGroup, h *handler.AdvertisementHandler) {
	ads := api.Group("/advertisements")
	ads.GET("/home-banners", h.GetHomeBanners)
}
