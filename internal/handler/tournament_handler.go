package handler

import (
	"net/http"

	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type TournamentHandler struct {
	service *service.TournamentService
}

func NewTournamentHandler(s *service.TournamentService) *TournamentHandler {
	return &TournamentHandler{service: s}
}

// CRUD

func (h *TournamentHandler) Create(c *gin.Context) {
	var t tournament.CreateTournamentRequest

	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CreateTournament(&t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, t)
}

func (h *TournamentHandler) GetByID(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	tour, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tournament not found"})
		return
	}

	c.JSON(http.StatusOK, tour)
}

func (h *TournamentHandler) GetAll(c *gin.Context) {
	clubID, _ := httpx.ParseOptionalID(c, "clubId")

	tournaments, err := h.service.GetAll(clubID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tournaments)
}

func (h *TournamentHandler) Update(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req tournament.UpdateTournamentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Update(id, userID, req); err != nil {
		httpx.UpdateErrors(c, err)
		return
	}

	c.JSON(200, gin.H{"message": "updated"})
}

func (h *TournamentHandler) Delete(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(id, userID); err != nil {
		httpx.UpdateErrors(c, err)
		return
	}

	c.JSON(200, gin.H{"message": "deleted"})
}

// Players

func (h *TournamentHandler) RegisterUser(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.RegisterUser(id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "registered"})
}

func (h *TournamentHandler) UnRegisterUser(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.UnRegisterUser(id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "unregistered"})
}

// Lifecycle

func (h *TournamentHandler) StartTournament(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.StartTournament(id, userID); err != nil {
		httpx.UpdateErrors(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tournament started"})
}

func (h *TournamentHandler) FinishTournament(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.FinishTournament(id, userID); err != nil {
		httpx.UpdateErrors(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tournament finished"})
}
