package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterMatchRoutes(api *gin.RouterGroup, h *handler.MatchHandler, jwt *jwt.Manager) {
	matches := api.Group("/matches")

	auth := matches.Group("")
	auth.Use(middleware.AuthMiddleware(jwt))
	{
		auth.POST("/:id/start", h.StartMatch)
		auth.POST("/:id/pause", h.PauseMatch)
		auth.POST("/:id/resume", h.ResumeMatch)
		auth.PATCH("/:id/score", h.UpdateScores)
	}
}
