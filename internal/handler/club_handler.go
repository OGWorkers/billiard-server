package handler

import (
	"billiard-server/internal/dto/club"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"net/http"
	"strconv"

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
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	created, err := h.service.CreateClub(&t, userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *ClubHandler) GetMap(c *gin.Context) {
	list, err := h.service.GetMapMarkers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *ClubHandler) GetAll(c *gin.Context) {
	managerID, _ := httpx.ParseOptionalID(c, "managerId")
	country := httpx.OptionalString(c, "country")
	city := httpx.OptionalString(c, "city")
	q := httpx.OptionalString(c, "q")

	page := 0
	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			page = n
		}
	}
	limit := 0
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}

	byActivity := c.Query("active") == "true"

	out, err := h.service.ListCatalog(club.ClubCatalogQuery{
		ManagerID:  managerID,
		Country:    country,
		City:       city,
		Q:          q,
		Page:       page,
		Limit:      limit,
		ByActivity: byActivity,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, out)
}

func (h *ClubHandler) GetByID(c *gin.Context) {
	id, slug := httpx.IDOrSlug(c)

	var res club.ClubResponse
	var err error
	if slug != "" {
		res, err = h.service.GetBySlug(slug)
	} else {
		res, err = h.service.GetByID(id)
	}
	if err != nil {
		c.JSON(404, gin.H{"error": "Клуб не найден"})
		return
	}

	c.JSON(http.StatusOK, res)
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

func (h *ClubHandler) ListBranches(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	list, err := h.service.ListBranches(id)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *ClubHandler) CreateBranch(c *gin.Context) {
	clubID, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	var req club.CreateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	created, err := h.service.CreateBranch(clubID, userID, &req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *ClubHandler) UpdateBranch(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	var req club.UpdateBranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	updated, err := h.service.UpdateBranch(id, userID, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *ClubHandler) DeleteBranch(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteBranch(id, userID); err != nil {
		httpx.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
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

	targetUserID, ok := httpx.ParseIDParam(c, "userId")
	if !ok {
		return
	}

	err := h.service.RemoveManager(id, userID, targetUserID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusOK)
}
