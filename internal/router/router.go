package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	tournamentHandler *handler.TournamentHandler,
	userHandler *handler.UserHandler,
	clubHunder *handler.ClubHandler,
	jwtManager *jwt.Manager,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		tours := api.Group("/tournaments")
		{
			tours.POST("", tournamentHandler.Create)
			tours.GET("", tournamentHandler.GetAll)
			tours.GET(":id", tournamentHandler.GetByID)
		}
	}

	{
		users := api.Group("/users")
		{
			users.POST("/register", userHandler.Register)
			users.POST("/login", userHandler.Login)

			users.GET("/top", userHandler.GetTop)

			protected := users.Group("")
			protected.Use(middleware.AuthMiddleware(jwtManager))
			{
				protected.GET(":id", userHandler.GetByID)
			}
		}
	}
	{
		clubs := api.Group("clubs")
		{
			clubs.POST("", clubHunder.Create)
			clubs.GET("", clubHunder.GetAll)
			clubs.GET(":id", clubHunder.GetByID)
		}
	}

	return r
}
