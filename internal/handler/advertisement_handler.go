package handler

import (
	"net/http"
	"strconv"

	"billiard-server/internal/dto/advertisement"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type AdvertisementHandler struct {
	service *service.AdvertisementService
}

func NewAdvertisementHandler(s *service.AdvertisementService) *AdvertisementHandler {
	return &AdvertisementHandler{service: s}
}

func (h *AdvertisementHandler) Create(c *gin.Context) {
	var req advertisement.CreateAdvertisementRequest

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

func (h *AdvertisementHandler) GetByID(c *gin.Context) {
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

func (h *AdvertisementHandler) GetAll(c *gin.Context) {
	q := parseAdvertisementListQuery(c)

	res, err := h.service.List(q)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AdvertisementHandler) Update(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	var req advertisement.UpdateAdvertisementRequest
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

func (h *AdvertisementHandler) Delete(c *gin.Context) {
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

func (h *AdvertisementHandler) GetHomeBanners(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

	items, err := h.service.ListHomeBanners(limit)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, items)
}

func parseAdvertisementListQuery(c *gin.Context) advertisement.ListQuery {
	q := advertisement.ListQuery{}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	q.Page = page
	q.Limit = limit

	q.Search = httpx.OptionalString(c, "search")

	return q
}
