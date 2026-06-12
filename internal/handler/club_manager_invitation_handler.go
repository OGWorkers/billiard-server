package handler

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ClubManagerInvitationHandler struct {
	service *service.ClubManagerInvitationService
}

func NewClubManagerInvitationHandler(s *service.ClubManagerInvitationService) *ClubManagerInvitationHandler {
	return &ClubManagerInvitationHandler{service: s}
}

func (h *ClubManagerInvitationHandler) Create(c *gin.Context) {
	clubID, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	senderID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	var body club.CreateManagerInvitationBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}
	res, err := h.service.Create(clubID, senderID, body.UserID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *ClubManagerInvitationHandler) Respond(c *gin.Context) {
	invitationID, ok := httpx.ParseIDParam(c, "id")
	if !ok {
		return
	}
	actingUserID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	var body club.RespondManagerInvitationBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}
	var st domain.ClubManagerInvitationStatus
	switch body.Status {
	case "approved":
		st = domain.ClubManagerInvitationApproved
	case "accepted":
		st = domain.ClubManagerInvitationApproved
	case "rejected":
		st = domain.ClubManagerInvitationRejected
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Статус должен быть approved или rejected"})
		return
	}
	if err := h.service.Respond(invitationID, actingUserID, st); err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ClubManagerInvitationHandler) ListIncoming(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	list, err := h.service.ListIncoming(userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *ClubManagerInvitationHandler) ListOutgoing(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	list, err := h.service.ListOutgoing(userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *ClubManagerInvitationHandler) Revoke(c *gin.Context) {
	id, ok := httpx.ParseIDParam(c, "id")
	if !ok {
		return
	}
	senderID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	if err := h.service.Revoke(id, senderID); err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
