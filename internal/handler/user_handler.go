package handler

import (
	"net/http"

	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/dto/user_settings"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service       *service.UserService
	unreadService *service.ApplicationUnreadService
}

func NewUserHandler(s *service.UserService, unread *service.ApplicationUnreadService) *UserHandler {
	return &UserHandler{
		service:       s,
		unreadService: unread,
	}
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	res, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(404, gin.H{"error": "Пользователь не найден"})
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
		c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) UpdateSettings(c *gin.Context) {
	var req user_settings.UserSettingsUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.UpdateSettings(userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) Update(c *gin.Context) {
	var req user.UserUpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.Update(userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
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
		c.JSON(404, gin.H{"error": "Пользователь не найден"})
		return
	}

	c.JSON(200, res)
}

func (h *UserHandler) SubmitApplication(c *gin.Context) {
	var req user.ApplicationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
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
			httpx.HandleError(c, err)
		}
		return
	}

	c.JSON(http.StatusCreated, app)
}

func (h *UserHandler) GetMyApplication(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.GetMyApplication(userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) GetMySubscription(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.service.GetMySubscription(userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) MarkSubscriptionPaid(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req struct {
		PayerName string `json:"payerName"`
	}
	_ = c.ShouldBindJSON(&req)

	if err := h.service.MarkSubscriptionPaid(userID, req.PayerName); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *UserHandler) CancelMyJuridicalApplication(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.CancelMyJuridicalApplication(userID); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UserHandler) SearchUsers(c *gin.Context) {
	if _, ok := httpx.RequireUserID(c); !ok {
		return
	}
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusOK, []club.UserSearchItem{})
		return
	}
	list, err := h.service.SearchUsersByName(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// SearchJuridical — то же, что SearchUsers; оставлен для совместимости со старым URL /search/juridical.
func (h *UserHandler) SearchJuridical(c *gin.Context) {
	h.SearchUsers(c)
}

func (h *UserHandler) GetApplicationUnreadSummary(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	res, err := h.unreadService.GetSummary(userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) MarkApplicationUnreadSeen(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req user.MarkApplicationSeenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	if err := h.unreadService.MarkSeen(userID, &req); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
