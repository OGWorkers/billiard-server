package handler

import (
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RatingHandler struct {
	service *service.RatingService
}

func NewRatingHandler(s *service.RatingService) *RatingHandler {
	return &RatingHandler{
		service: s,
	}
}

func (h *RatingHandler) GetTop(c *gin.Context) {
	categoryID, _ := httpx.ParseOptionalID(c, "categoryId")

	if categoryID == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "categoryId is required",
		})
		return
	}

	result, err := h.service.GetTop(*categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
