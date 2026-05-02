package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterGeocodeRoutes(api *gin.RouterGroup, h *handler.GeocodeHandler, jwt *jwt.Manager) {
	g := api.Group("/geocode")
	g.Use(middleware.AuthMiddleware(jwt))
	g.POST("", h.Geocode)
}
