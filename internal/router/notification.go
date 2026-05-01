package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterNotificationRoutes(api *gin.RouterGroup, h *handler.NotificationHandler, jwt *jwt.Manager) {
	notifications := api.Group("/notifications")
	notifications.Use(middleware.AuthMiddleware(jwt))
	{
		notifications.GET("", h.List)
		notifications.PATCH("/:id/read", h.MarkAsRead)
	}
}
