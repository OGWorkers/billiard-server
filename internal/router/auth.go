package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(api *gin.RouterGroup, h *handler.AuthHandler, jwt *jwt.Manager) {

	auth := api.Group("/auth")
	{
		auth.POST("/logout", h.Logout)
	}
}
