package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterTournamentRoutes(api *gin.RouterGroup, h *handler.TournamentHandler, jwt *jwt.Manager) {
	tours := api.Group("/tournaments")
	tours.GET("", h.GetAll)
	tours.GET("/:id", h.GetByID)
	tours.GET("/:id/bracket", h.GetBracket)

	authTours := tours.Group("")
	authTours.Use(middleware.AuthMiddleware(jwt))
	{
		authTours.POST("", h.Create)
		authTours.PATCH("/:id", h.Update)
		authTours.DELETE("/:id", h.Delete)

		authTours.POST("/:id/players", h.RegisterUser)
		authTours.DELETE("/:id/players", h.UnRegisterUser)

		authTours.PATCH("/:id/seeds", h.UpdateSeeds)

		authTours.POST("/:id/bracket/preview", h.PreviewBracket)
		authTours.POST("/:id/bracket", h.SaveBracket)

		authTours.POST("/:id/start", h.StartTournament)
		authTours.POST("/:id/finish", h.FinishTournament)
	}
}
