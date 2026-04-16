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
		auth.PATCH("/:id/start", h.StartMatch)
		auth.PATCH("/:id/pause", h.PauseMatch)
		auth.PATCH("/:id/resume", h.ResumeMatch)
		auth.PATCH("/:id/score", h.UpdateScores)
	}
}
