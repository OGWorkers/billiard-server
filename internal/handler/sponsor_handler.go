package handler

import (
	"net/http"
	"strconv"

	"billiard-server/internal/dto/sponsor"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type SponsorHandler struct {
	service *service.SponsorService
}

func NewSponsorHandler(s *service.SponsorService) *SponsorHandler {
	return &SponsorHandler{service: s}
}

func (h *SponsorHandler) Create(c *gin.Context) {
	var req sponsor.CreateSponsorRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	created, err := h.service.Create(&req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *SponsorHandler) GetByID(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	res, err := h.service.GetByID(id)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *SponsorHandler) GetAll(c *gin.Context) {
	q := parseSponsorListQuery(c)

	res, err := h.service.List(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *SponsorHandler) Update(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	var req sponsor.UpdateSponsorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest(httpx.LocalizeBindError(err)))
		return
	}

	updated, err := h.service.Update(id, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *SponsorHandler) Delete(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(id); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func parseSponsorListQuery(c *gin.Context) sponsor.ListQuery {
	q := sponsor.ListQuery{}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	q.Page = page
	q.Limit = limit

	q.Search = httpx.OptionalString(c, "search")
	q.Currency = httpx.OptionalString(c, "currency")
	q.Tier = httpx.OptionalString(c, "tier")

	q.Sort = httpx.OptionalString(c, "sort")
	q.Order = httpx.OptionalString(c, "order")

	return q
}
