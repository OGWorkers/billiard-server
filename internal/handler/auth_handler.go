package handler

import (
	"billiard-server/config"
	"billiard-server/internal/auth/jwt"
	auth_dto "billiard-server/internal/dto/auth"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
	jwt     *jwt.Manager
	cfg     *config.Config
}

func NewAuthHandler(service *service.AuthService, jwt *jwt.Manager, cfg *config.Config) *AuthHandler {
	return &AuthHandler{service: service, jwt: jwt, cfg: cfg}
}

func (h *AuthHandler) setRefreshCookie(c *gin.Context, refresh string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		Path:     "/",
		MaxAge:   int(h.cfg.RefreshTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
}

func (h *AuthHandler) clearRefreshCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	h.clearRefreshCookie(c)
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req auth_dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	res, err := h.service.Register(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req auth_dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	access, refresh, userRes, err := h.service.Login(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	h.setRefreshCookie(c, refresh)

	c.JSON(http.StatusOK, gin.H{
		"accessToken": access,
		"user":        userRes,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Отсутствует токен обновления сессии"})
		return
	}

	access, refresh, err := h.service.Refresh(refreshToken)
	if err != nil {
		h.clearRefreshCookie(c)
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	h.setRefreshCookie(c, refresh)

	c.JSON(http.StatusOK, gin.H{
		"accessToken": access,
	})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req auth_dto.ChangePasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	err := h.service.ChangePassword(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
}
