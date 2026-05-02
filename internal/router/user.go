package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(api *gin.RouterGroup, h *handler.UserHandler, jwt *jwt.Manager) {
	users := api.Group("/users")

	users.GET("/:id", h.GetByID)

	protected := users.Group("")
	protected.Use(middleware.AuthMiddleware(jwt))
	{
		protected.GET("/me", h.Me)
		protected.GET("/me/settings", h.GetMySettings)
		protected.PATCH("/me", h.Update)
		protected.PATCH("/me/settings", h.UpdateSettings)
		protected.POST("/me/application", h.SubmitApplication)
	}
}
