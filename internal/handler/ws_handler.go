package handler

import (
	"net/http"

	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/ws"

	"github.com/gin-gonic/gin"
	gws "github.com/gorilla/websocket"
)

type WSHandler struct {
	hub        *ws.Hub
	jwtManager *jwt.Manager
	upgrader   gws.Upgrader
}

func NewWSHandler(hub *ws.Hub, jwtManager *jwt.Manager) *WSHandler {
	return &WSHandler{
		hub:        hub,
		jwtManager: jwtManager,
		upgrader: gws.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			// CORS на уровне HTTP не требуется для WS-handshake, но фронт может ходить с другого origin.
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (h *WSHandler) Handle(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Отсутствует токен авторизации"})
		return
	}

	claims, err := h.jwtManager.Parse(token)
	if err != nil || claims.Type != "access" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Сессия истекла. Войдите снова."})
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	go ws.Serve(h.hub, conn, claims.UserID)
}
