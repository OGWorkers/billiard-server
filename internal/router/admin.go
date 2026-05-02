package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterAdminRoutes(r *gin.RouterGroup, h *handler.AdminHandler, sponsor *handler.SponsorHandler, jwt *jwt.Manager) {
	admin := r.Group("/admin")

	admin.POST("/login", h.Login)

	protected := admin.Group("")
	protected.Use(middleware.AuthMiddleware(jwt), middleware.AdminOnly())
	{
		protected.GET("/applications", h.GetApplications)
		protected.PATCH("/applications/:id", h.UpdateRequestStatus)
		protected.GET("/stats", h.GetAdminStats)

		protected.POST("/sponsors", sponsor.Create)
		protected.PATCH("/sponsors/:id", sponsor.Update)
		protected.DELETE("/sponsors/:id", sponsor.Delete)
	}
}
