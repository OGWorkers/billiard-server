package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	tournamentHandler *handler.TournamentHandler,
	clubHandler *handler.ClubHandler,
	ratingHandler *handler.PlayerStatsHandler,
	statsHandler *handler.StatsHandler,
	matchHandler *handler.MatchHandler,
	jwtManager *jwt.Manager,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")

	{
		auth := api.Group("/auth")
		{
			auth.POST("/logout", authHandler.Logout)
		}
	}
	{
		users := api.Group("/users")
		{
			users.POST("/register", userHandler.Register)
			users.POST("/login", userHandler.Login)
			users.GET("/:id", userHandler.GetByID)

			protected := users.Group("")
			protected.Use(middleware.AuthMiddleware(jwtManager))
			{
				protected.GET("/me", userHandler.Me)
				protected.PATCH("/me", userHandler.Update)
			}
		}
	}
	{
		clubs := api.Group("clubs")
		{
			clubs.GET("", clubHandler.GetAll)
			clubs.GET("/:id", clubHandler.GetByID)

			authClubs := clubs.Group("")
			authClubs.Use(middleware.AuthMiddleware(jwtManager))
			{
				authClubs.POST("", clubHandler.Create)
				authClubs.PATCH("/:id", clubHandler.Update)
				authClubs.DELETE("/:id", clubHandler.Delete)

				authClubs.POST("/:id/managers/:userId", clubHandler.AddManager)
				authClubs.DELETE("/:id/managers/:userId", clubHandler.RemoveManager)
			}
		}
	}
	{
		tours := api.Group("/tournaments")
		{
			tours.GET("", tournamentHandler.GetAll)
			tours.GET("/:id", tournamentHandler.GetByID)
			tours.GET("/:id/bracket", tournamentHandler.GetBracket)

			authTours := tours.Group("")
			authTours.Use(middleware.AuthMiddleware(jwtManager))
			{
				authTours.POST("", tournamentHandler.Create)
				authTours.PATCH("/:id", tournamentHandler.Update)
				authTours.DELETE("/:id", tournamentHandler.Delete)

				authTours.POST("/:id/players", tournamentHandler.RegisterUser)
				authTours.DELETE("/:id/players", tournamentHandler.UnRegisterUser)

				authTours.POST("/:id/start", tournamentHandler.StartTournament)
				authTours.POST("/:id/finish", tournamentHandler.FinishTournament)
			}
		}

		matches := api.Group("/matches")
		{
			authMatches := matches.Group("")
			authMatches.Use(middleware.AuthMiddleware(jwtManager))
			{
				authMatches.PATCH("/:id/score", matchHandler.UpdateScores)
			}
		}
	}
	{
		ratings := api.Group("/ratings")
		{
			ratings.GET("/top", ratingHandler.GetTop)
		}
	}

	{
		stats := api.Group("stats")
		{
			stats.GET("", statsHandler.Get)
		}
	}

	return r
}
