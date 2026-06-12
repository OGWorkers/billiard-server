package handler

import (
	"net/http"

	"billiard-server/internal/dto/site_contact"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type SiteContactHandler struct {
	service *service.SiteContactService
}

func NewSiteContactHandler(s *service.SiteContactService) *SiteContactHandler {
	return &SiteContactHandler{service: s}
}

func (h *SiteContactHandler) GetPublic(c *gin.Context) {
	res, err := h.service.Get()
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *SiteContactHandler) GetAdmin(c *gin.Context) {
	res, err := h.service.Get()
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *SiteContactHandler) Update(c *gin.Context) {
	var req site_contact.UpdateSiteContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	res, err := h.service.Update(req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}
