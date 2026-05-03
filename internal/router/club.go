package router

import (
	"billiard-server/internal/auth/abilities"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterClubRoutes(api *gin.RouterGroup, h *handler.ClubHandler, inv *handler.ClubManagerInvitationHandler, jwt *jwt.Manager) {
	clubs := api.Group("/clubs")

	clubs.GET("", h.GetAll)
	clubs.GET("/map", h.GetMap)
	clubs.GET("/:id/branches", h.ListBranches)
	clubs.GET("/:id", h.GetByID)

	auth := clubs.Group("")
	auth.Use(middleware.AuthMiddleware(jwt))
	{
		auth.POST("", middleware.RequireAbility(abilities.ClubCreate), h.Create)
		auth.PATCH("/:id", h.Update)
		auth.DELETE("/:id", h.Delete)

		auth.POST("/:id/branches", h.CreateBranch)

		auth.POST("/:id/manager-invitations", inv.Create)
		auth.DELETE("/:id/managers/:userId", h.RemoveManager)
	}

	branches := api.Group("/branches")
	branches.Use(middleware.AuthMiddleware(jwt))
	{
		branches.PUT("/:id", h.UpdateBranch)
		branches.DELETE("/:id", h.DeleteBranch)
	}
}
