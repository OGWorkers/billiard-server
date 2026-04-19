package handler

import (
	"net/http"
	"strings"

	"billiard-server/internal/domain"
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
	var req tournament.CreateTournamentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(err.Error()))
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	created, err := h.service.CreateTournament(&req, userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, created)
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
	participantID, _ := httpx.ParseOptionalID(c, "participantId")
	status, ok := parseTournamentStatus(c)
	if !ok {
		return
	}

	tournaments, err := h.service.GetAll(clubID, participantID, status)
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

	updated, err := h.service.Update(id, userID, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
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
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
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
		httpx.HandleError(c, err)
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
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tournament finished"})
}

func (h *TournamentHandler) GetBracket(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	bracket, err := h.service.GetBracket(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "bracket not found"})
		return
	}

	c.JSON(http.StatusOK, bracket)
}

func parseTournamentStatus(c *gin.Context) (*domain.TournamentStatus, bool) {
	rawStatusPtr := httpx.OptionalString(c, "status")
	if rawStatusPtr == nil {
		return nil, true
	}

	rawStatus := strings.TrimSpace(strings.ToLower(*rawStatusPtr))
	if rawStatus == "" {
		return nil, true
	}

	status := domain.TournamentStatus(rawStatus)
	if !domain.IsValidTournamentStatus(status) {
		httpx.HandleError(c, httpx.ErrBadRequest("status must be one of: upcoming, ongoing, finished"))
		return nil, false
	}

	return &status, true
}
