package handler

import (
	"net/http"
	"strconv"
	"strings"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"billiard-server/internal/timeutil"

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
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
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
	id, slug := httpx.IDOrSlug(c)

	var tour tournament.TournamentResponse
	var err error
	if slug != "" {
		tour, err = h.service.GetBySlug(slug)
	} else {
		tour, err = h.service.GetByID(id)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Турнир не найден"})
		return
	}

	c.JSON(http.StatusOK, tour)
}

func (h *TournamentHandler) GetAll(c *gin.Context) {
	q, ok := parseTournamentListQuery(c)
	if !ok {
		return
	}

	tournaments, err := h.service.GetAll(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tournaments)
}

func parseTournamentListQuery(c *gin.Context) (tournament.ListQuery, bool) {
	q := tournament.ListQuery{}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	q.Page = page
	q.Limit = limit

	clubID, ok := httpx.ParseOptionalID(c, "clubId")
	if !ok {
		return q, false
	}
	q.ClubID = clubID

	participantID, ok := httpx.ParseOptionalID(c, "participantId")
	if !ok {
		return q, false
	}
	q.ParticipantID = participantID

	managerID, ok := httpx.ParseOptionalID(c, "managerId")
	if !ok {
		return q, false
	}
	q.ManagerID = managerID

	status, ok := parseTournamentStatus(c)
	if !ok {
		return q, false
	}
	q.Status = status

	q.Search = httpx.OptionalString(c, "search")

	q.DateFrom = timeutil.ParseDate(httpx.OptionalString(c, "dateFrom"))
	q.DateTo = timeutil.ParseDate(httpx.OptionalString(c, "dateTo"))

	q.Sort = httpx.OptionalString(c, "sort")
	q.Order = httpx.OptionalString(c, "order")

	return q, true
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
		c.JSON(400, gin.H{"error": httpx.LocalizeBindError(err)})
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

func (h *TournamentHandler) UpdateSeeds(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req tournament.UpdateSeedsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	if err := h.service.UpdateParticipantSeeds(id, userID, req.Order); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "seeds updated"})
}

func (h *TournamentHandler) PreviewBracket(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req tournament.PreviewBracketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	bracket, slots, err := h.service.PreviewBracket(id, userID, req.Variant, req.Slots)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, tournament.PreviewBracketResponse{Slots: slots, Bracket: bracket})
}

func (h *TournamentHandler) SaveBracket(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req tournament.SaveBracketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	if err := h.service.SaveBracket(id, userID, req.Slots); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "bracket saved"})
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

	result, err := h.service.FinishTournament(id, userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *TournamentHandler) GetBracket(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	bracket, err := h.service.GetBracket(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Сетка не найдена"})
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
		httpx.HandleError(c, httpx.ErrBadRequest("status должен быть: upcoming, ongoing или finished"))
		return nil, false
	}

	return &status, true
}
