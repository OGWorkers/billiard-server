package handler

import (
	"billiard-server/internal/dto/club"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ClubHandler struct {
	service *service.ClubService
}

func NewClubHandler(s *service.ClubService) *ClubHandler {
	return &ClubHandler{service: s}
}

func (h *ClubHandler) Create(c *gin.Context) {
	var t club.CreateClubRequest

	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	created, err := h.service.CreateClub(&t, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *ClubHandler) GetAll(c *gin.Context) {
	managerID, _ := httpx.ParseOptionalID(c, "managerId")

	clubs, err := h.service.GetAll(managerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clubs)
}

func (h *ClubHandler) GetByID(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	club, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(404, gin.H{"error": "club not found"})
		return
	}

	c.JSON(http.StatusOK, club)
}

func (h *ClubHandler) Update(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req club.UpdateClubRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.Update(id, userID, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *ClubHandler) Delete(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(id, userID); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *ClubHandler) AddManager(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req club.ClubManagerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.AddManager(id, userID, req.UserID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusOK)
}

func (h *ClubHandler) RemoveManager(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req club.ClubManagerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.RemoveManager(id, userID, req.UserID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusOK)
}
