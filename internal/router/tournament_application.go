package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterTournamentApplicationRoutes(api *gin.RouterGroup, h *handler.TournamentApplicationHandler, jwt *jwt.Manager) {
	tours := api.Group("/tournaments")

	authTours := tours.Group("")
	authTours.Use(middleware.AuthMiddleware(jwt))
	{
		authTours.POST("/applications", h.Create)
		authTours.GET("/applications/my", h.GetMy)
		authTours.DELETE("/applications/:id", h.CancelMy)
		authTours.GET("/:id/applications", h.GetByTournament)
		authTours.PATCH("/applications/:id/status", h.UpdateStatus)
	}
}
