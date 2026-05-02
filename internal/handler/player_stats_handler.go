package handler

import (
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PlayerStatsHandler struct {
	service *service.PlayerStatsService
}

func NewPlayerStatsHandler(s *service.PlayerStatsService) *PlayerStatsHandler {
	return &PlayerStatsHandler{
		service: s,
	}
}

func (h *PlayerStatsHandler) GetTop(c *gin.Context) {
	categoryID, _ := httpx.ParseOptionalID(c, "categoryId")

	if categoryID == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "categoryId is required",
		})
		return
	}

	var limit *int
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = &n
		}
	}

	result, err := h.service.GetTop(*categoryID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
