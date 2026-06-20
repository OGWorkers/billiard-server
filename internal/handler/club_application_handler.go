package handler

import (
	"net/http"
	"strconv"

	clubdto "billiard-server/internal/dto/club"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type ClubApplicationHandler struct {
	service *service.ClubApplicationService
}

func NewClubApplicationHandler(s *service.ClubApplicationService) *ClubApplicationHandler {
	return &ClubApplicationHandler{service: s}
}

func (h *ClubApplicationHandler) Submit(c *gin.Context) {
	var req clubdto.CreateClubRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.Submit(userID, &req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *ClubApplicationHandler) GetMy(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.GetMy(userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	if res == nil {
		c.JSON(http.StatusOK, gin.H{"application": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"application": res})
}

func (h *ClubApplicationHandler) CancelMy(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.CancelMy(userID); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *ClubApplicationHandler) ListForAdmin(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	items, total, err := h.service.ListForAdmin(status, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *ClubApplicationHandler) UpdateAdmin(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	var body struct {
		Action  string `json:"action"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}
	if body.Action == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите действие"})
		return
	}

	if err := h.service.UpdateAdmin(id, body.Action, body.Comment); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
