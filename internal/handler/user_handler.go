package handler

import (
	"net/http"

	"billiard-server/config"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/dto/user_settings"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(s *service.UserService, cfg *config.Config) *UserHandler {
	return &UserHandler{
		service: s,
	}
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	res, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}

	c.JSON(200, res)
}

func (h *UserHandler) GetMySettings(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.GetMySettings(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) UpdateSettings(c *gin.Context) {
	var req user_settings.UserSettingsUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.UpdateSettings(userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) Update(c *gin.Context) {
	var req user.UserUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.Update(userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) Me(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.GetByID(userID)
	if err != nil {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}

	c.JSON(200, res)
}

func (h *UserHandler) SubmitApplication(c *gin.Context) {
	var req user.ApplicationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	app, err := h.service.SubmitApplication(userID, req)
	if err != nil {
		switch err.Error() {
		case "only physical users can apply", "pending application already exists":
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, app)
}

func (h *UserHandler) SearchJuridical(c *gin.Context) {
	if _, ok := httpx.RequireUserID(c); !ok {
		return
	}
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusOK, []club.JuridicalUserSearchItem{})
		return
	}
	list, err := h.service.SearchJuridicalUsers(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}
