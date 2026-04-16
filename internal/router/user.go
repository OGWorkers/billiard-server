package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(api *gin.RouterGroup, h *handler.UserHandler, jwt *jwt.Manager) {
	users := api.Group("/users")

	users.POST("/register", h.Register)
	users.POST("/login", h.Login)
	users.GET("/:id", h.GetByID)

	protected := users.Group("")
	protected.Use(middleware.AuthMiddleware(jwt))
	{
		protected.GET("/me", h.Me)
		protected.PATCH("/me", h.Update)
	}
}
