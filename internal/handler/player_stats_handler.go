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

	limit := 40
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	offset := 0
	if v := c.Query("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	result, total, err := h.service.GetTop(*categoryID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.Header("X-Limit", strconv.Itoa(limit))
	c.Header("X-Offset", strconv.Itoa(offset))
	c.JSON(http.StatusOK, result)
}
