package handler

import (
	"billiard-server/internal/dto/match"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MatchHandler struct {
	service *service.MatchService
}

func NewMatchHandler(s *service.MatchService) *MatchHandler {
	return &MatchHandler{service: s}
}

// CRUD

func (h *MatchHandler) UpdateScores(c *gin.Context) {
	var req match.UpdateMatchRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(err.Error()))
		return
	}

	matchID, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	err := h.service.UpdateScores(matchID, userID, req.Score1, req.Score2)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusOK)
}
