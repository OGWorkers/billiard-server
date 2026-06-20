package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(api *gin.RouterGroup, h *handler.UserHandler, inv *handler.ClubManagerInvitationHandler, clubApp *handler.ClubApplicationHandler, jwt *jwt.Manager) {
	users := api.Group("/users")

	protected := users.Group("")
	protected.Use(middleware.AuthMiddleware(jwt))
	{
		protected.GET("/search", h.SearchUsers)
		protected.GET("/search/juridical", h.SearchJuridical)
		protected.GET("/me", h.Me)
		protected.GET("/me/manager-invitations/incoming", inv.ListIncoming)
		protected.GET("/me/manager-invitations/outgoing", inv.ListOutgoing)
		protected.GET("/me/settings", h.GetMySettings)
		protected.GET("/me/application-unread", h.GetApplicationUnreadSummary)
		protected.POST("/me/application-unread/mark-seen", h.MarkApplicationUnreadSeen)
		protected.PATCH("/me", h.Update)
		protected.PATCH("/me/settings", h.UpdateSettings)
		protected.GET("/me/application", h.GetMyApplication)
		protected.POST("/me/application", h.SubmitApplication)
		protected.DELETE("/me/application", h.CancelMyJuridicalApplication)
		protected.GET("/me/subscription", h.GetMySubscription)
		protected.POST("/me/subscription/mark-paid", h.MarkSubscriptionPaid)
		protected.GET("/me/club-application", clubApp.GetMy)
		protected.POST("/me/club-application", clubApp.Submit)
		protected.DELETE("/me/club-application", clubApp.CancelMy)
	}

	users.GET("/:id", h.GetByID)
}
