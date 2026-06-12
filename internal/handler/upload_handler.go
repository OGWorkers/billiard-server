package handler

import (
	"net/http"

	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	service *service.UploadService
}

func NewUploadHandler(s *service.UploadService) *UploadHandler {
	return &UploadHandler{service: s}
}

func (h *UploadHandler) UploadImage(c *gin.Context) {
	category := c.Param("category")

	fh, err := c.FormFile("file")
	if err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest("Необходимо загрузить файл"))
		return
	}

	url, err := h.service.SaveImage(category, fh)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"url": url})
}
