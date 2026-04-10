package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	tournamentHandler *handler.TournamentHandler,
	userHandler *handler.UserHandler,
	clubHunder *handler.ClubHandler,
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
		const usersPoints = "/users"
		users := api.Group(usersPoints)
		{
			users.POST("/register", userHandler.Register)
			users.POST("/login", userHandler.Login)
			users.GET(":id", userHandler.GetByID)
		}

		api.GET("/players", userHandler.GetAll)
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
