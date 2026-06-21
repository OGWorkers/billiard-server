package router

import (
	"time"

	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/handler"
	"billiard-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterAdminRoutes(r *gin.RouterGroup, h *handler.AdminHandler, clubApp *handler.ClubApplicationHandler, sponsor *handler.SponsorHandler, advertisement *handler.AdvertisementHandler, siteContact *handler.SiteContactHandler, subscriptionPayment *handler.SubscriptionPaymentHandler, jwt *jwt.Manager) {
	admin := r.Group("/admin")

	admin.POST("/login", middleware.RateLimit(5, time.Minute), h.Login)

	protected := admin.Group("")
	protected.Use(middleware.AuthMiddleware(jwt), middleware.AdminOnly())
	{
		protected.GET("/applications", h.GetApplications)
		protected.PATCH("/applications/:id", h.UpdateRequestStatus)
		protected.GET("/club-applications", clubApp.ListForAdmin)
		protected.PATCH("/club-applications/:id", clubApp.UpdateAdmin)
		protected.GET("/stats", h.GetAdminStats)

		protected.POST("/sponsors", sponsor.Create)
		protected.PATCH("/sponsors/:id", sponsor.Update)
		protected.DELETE("/sponsors/:id", sponsor.Delete)

		protected.GET("/advertisements", advertisement.GetAll)
		protected.GET("/advertisements/:id", advertisement.GetByID)
		protected.POST("/advertisements", advertisement.Create)
		protected.PATCH("/advertisements/:id", advertisement.Update)
		protected.DELETE("/advertisements/:id", advertisement.Delete)

		protected.GET("/site-contact", siteContact.GetAdmin)
		protected.PATCH("/site-contact", siteContact.Update)

		RegisterAdminSubscriptionPaymentRoutes(protected, subscriptionPayment)
	}
}
