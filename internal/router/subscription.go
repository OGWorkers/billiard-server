package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterSubscriptionRoutes(api *gin.RouterGroup, h *handler.SubscriptionPaymentHandler) {
	api.GET("/subscription/payment-info", h.GetPaymentInfo)
}

func RegisterAdminSubscriptionPaymentRoutes(admin *gin.RouterGroup, h *handler.SubscriptionPaymentHandler) {
	admin.GET("/subscription-payment", h.GetAdminSettings)
	admin.PATCH("/subscription-payment", h.UpdateAdminSettings)
}
