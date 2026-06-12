package handler

import (
	"net/http"

	subscription_dto "billiard-server/internal/dto/subscription"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type SubscriptionPaymentHandler struct {
	service *service.SubscriptionPaymentService
}

func NewSubscriptionPaymentHandler(s *service.SubscriptionPaymentService) *SubscriptionPaymentHandler {
	return &SubscriptionPaymentHandler{service: s}
}

func (h *SubscriptionPaymentHandler) GetPaymentInfo(c *gin.Context) {
	res, err := h.service.GetPaymentInfo()
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *SubscriptionPaymentHandler) GetAdminSettings(c *gin.Context) {
	res, err := h.service.GetPaymentInfo()
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *SubscriptionPaymentHandler) UpdateAdminSettings(c *gin.Context) {
	var req subscription_dto.UpdatePaymentSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	res, err := h.service.UpdateSettings(req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}
