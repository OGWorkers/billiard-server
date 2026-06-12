package handler

import (
	"net/http"

	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type TournamentApplicationHandler struct {
	service *service.TournamentApplicationService
}

func NewTournamentApplicationHandler(s *service.TournamentApplicationService) *TournamentApplicationHandler {
	return &TournamentApplicationHandler{service: s}
}

func (h *TournamentApplicationHandler) Create(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req tournament.CreateApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	res, err := h.service.Create(userID, &req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *TournamentApplicationHandler) GetByTournament(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	apps, err := h.service.GetByTournament(id, userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, apps)
}

func (h *TournamentApplicationHandler) GetMy(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	apps, err := h.service.GetMy(userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, apps)
}

func (h *TournamentApplicationHandler) CancelMy(c *gin.Context) {
	id, ok := httpx.ParseIDParam(c, "id")
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.CancelMyApplication(id, userID); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *TournamentApplicationHandler) UpdateStatus(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req tournament.UpdateApplicationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	if err := h.service.UpdateStatus(id, userID, &req); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
