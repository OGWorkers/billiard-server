package handler

import (
	"net/http"

	"billiard-server/internal/domain"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type ClubHandler struct {
	service *service.ClubService
}

func NewClubHandler(s *service.ClubService) *ClubHandler {
	return &ClubHandler{service: s}
}

func (h *ClubHandler) Create(c *gin.Context) {
	var t domain.Club

	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.service.CreateClub(&t)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, created)
}

func (h *ClubHandler) GetAll(c *gin.Context) {
	users, err := h.service.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, users)
}
