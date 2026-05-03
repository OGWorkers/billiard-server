package router

import (
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterWSRoutes(r *gin.Engine, h *handler.WSHandler) {
	r.GET("/ws", h.Handle)
}
