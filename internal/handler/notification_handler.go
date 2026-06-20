package handler

import (
	"errors"
	"net/http"

	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NotificationHandler struct {
	service *service.NotificationService
}

func NewNotificationHandler(s *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: s}
}

func (h *NotificationHandler) List(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var items any
	var err error
	switch c.Query("scope") {
	case "subscription_application":
		items, err = h.service.ListSubscriptionApplicationsByUser(userID)
	case "tournament_application":
		items, err = h.service.ListTournamentApplicationsByUser(userID)
	case "club_application":
		items, err = h.service.ListClubApplicationsByUser(userID)
	default:
		items, err = h.service.ListByUser(userID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	err := h.service.MarkAsRead(userID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Уведомление не найдено"})
			return
		}
		var appErr *httpx.AppError
		if errors.As(err, &appErr) {
			httpx.HandleError(c, err)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
