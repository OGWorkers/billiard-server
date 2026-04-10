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
		t := api.Group("/tournaments")
		{
			t.POST("", tournamentHandler.Create)
			t.GET("", tournamentHandler.GetAll)
		}
	}

	{
		const usersPoints = "/users"
		u := api.Group(usersPoints)
		{
			u.POST("/register", userHandler.Register)
			u.POST("/login", userHandler.Login)
		}

		api.GET("/players", userHandler.GetAll)
	}
	{
		c := api.Group("clubs")

		{
			c.POST("", clubHunder.Create)
			c.GET("", clubHunder.GetAll)
		}
	}

	return r
}
