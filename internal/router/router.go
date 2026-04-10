package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(tournamentHandler *handler.TournamentHandler, userHandler *handler.UserHandler) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		t := api.Group("/tournaments")
		{
			t.POST("/", tournamentHandler.Create)
			t.GET("/", tournamentHandler.GetAll)
		}
	}

	{
		u := api.Group("/users")
		{
			u.POST("/register", userHandler.Register)
			u.POST("/login", userHandler.Login)
			u.GET("/", userHandler.GetAll)
		}
	}

	return r
}
