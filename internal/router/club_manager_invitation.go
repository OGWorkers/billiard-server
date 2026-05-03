package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterClubManagerInvitationRoutes(api *gin.RouterGroup, h *handler.ClubManagerInvitationHandler, jwt *jwt.Manager) {
	g := api.Group("/manager-invitations")
	g.Use(middleware.AuthMiddleware(jwt))
	{
		g.PATCH("/:id", h.Respond)
		g.DELETE("/:id", h.Revoke)
	}
}
