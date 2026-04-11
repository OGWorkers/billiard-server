package handler

import (
	"billiard-server/internal/auth/jwt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	jwt *jwt.Manager
}

func NewAuthHandler(jwt *jwt.Manager) *AuthHandler {
	return &AuthHandler{jwt: jwt}
}

func (h *AuthHandler) Logout(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	c.JSON(200, gin.H{"message": "logged out"})
}
