package router

import (
	"billiard-server/internal/auth/abilities"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterAnnouncementRoutes(api *gin.RouterGroup, h *handler.AnnouncementHandler, jwt *jwt.Manager) {
	announcements := api.Group("/announcements")

	announcements.GET("", h.GetAll)
	announcements.GET("/:id", h.GetByID)

	auth := announcements.Group("")
	auth.Use(middleware.AuthMiddleware(jwt))
	{
		auth.GET("/my", h.GetMy)

		auth.POST("", middleware.RequireAbility(abilities.AnnouncementCreate), h.Create)
		auth.PATCH("/:id", h.Update)
		auth.PATCH("/:id/status", h.UpdateStatus)
		auth.DELETE("/:id", h.Delete)
	}
}
