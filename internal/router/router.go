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
	clubHunder *handler.ClubHandler,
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
			users.GET("/top", userHandler.GetTop)
			users.GET("/:id", userHandler.GetByID)

			protected := users.Group("")
			protected.Use(middleware.AuthMiddleware(jwtManager))
			{
				protected.GET("/me", userHandler.Me)
			}
		}
	}
	{
		clubs := api.Group("clubs")
		{
			clubs.GET("", clubHunder.GetAll)
			clubs.GET("/:id", clubHunder.GetByID)

			authClubs := clubs.Group("")
			authClubs.Use(middleware.AuthMiddleware(jwtManager))
			{
				authClubs.POST("", clubHunder.Create)
				authClubs.PATCH("/:id", clubHunder.Update)
				authClubs.DELETE("/:id", clubHunder.Delete)
			}
		}
	}
	{
		tours := api.Group("/tournaments")
		{
			tours.GET("", tournamentHandler.GetAll)
			tours.GET("/:id", tournamentHandler.GetByID)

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
	}

	return r
}
