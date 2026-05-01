package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUploadRoutes(api *gin.RouterGroup, h *handler.UploadHandler, jwt *jwt.Manager) {
	uploads := api.Group("/uploads")
	uploads.Use(middleware.AuthMiddleware(jwt))
	{
		uploads.POST("/:category/images", h.UploadImage)
	}
}
