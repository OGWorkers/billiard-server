package router

import (
	"time"

	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(api *gin.RouterGroup, h *handler.AuthHandler, jwt *jwt.Manager) {
	auth := api.Group("/auth")

	{
		auth.POST("/register", middleware.RateLimit(5, time.Minute), h.Register)
		auth.POST("/login", middleware.RateLimit(10, time.Minute), h.Login)
		auth.POST("/logout", h.Logout)
		auth.POST("/refresh", h.Refresh)

		protected := auth.Group("")
		protected.Use(middleware.AuthMiddleware(jwt))

		protected.PATCH("/password", h.ChangePassword)
	}
}
