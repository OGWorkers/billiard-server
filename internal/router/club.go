package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterClubRoutes(api *gin.RouterGroup, h *handler.ClubHandler, jwt *jwt.Manager) {
	clubs := api.Group("/clubs")

	clubs.GET("", h.GetAll)
	clubs.GET("/:id", h.GetByID)

	auth := clubs.Group("")
	auth.Use(middleware.AuthMiddleware(jwt))
	{
		auth.POST("", h.Create)
		auth.PATCH("/:id", h.Update)
		auth.DELETE("/:id", h.Delete)

		auth.POST("/:id/managers/:userId", h.AddManager)
		auth.DELETE("/:id/managers/:userId", h.RemoveManager)
	}
}
