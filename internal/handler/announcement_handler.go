package handler

import (
	"net/http"
	"strconv"
	"strings"

	"billiard-server/internal/dto/announcement"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/service"

	"github.com/gin-gonic/gin"
)

type AnnouncementHandler struct {
	service *service.AnnouncementService
}

func NewAnnouncementHandler(s *service.AnnouncementService) *AnnouncementHandler {
	return &AnnouncementHandler{service: s}
}

func (h *AnnouncementHandler) Create(c *gin.Context) {
	var req announcement.CreateAnnouncementRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	created, err := h.service.Create(&req, userID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *AnnouncementHandler) GetAll(c *gin.Context) {
	q, ok := parseAnnouncementListQuery(c)
	if !ok {
		return
	}

	res, err := h.service.List(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AnnouncementHandler) GetMy(c *gin.Context) {
	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	q, ok := parseAnnouncementListQuery(c)
	if !ok {
		return
	}

	q.SellerID = &userID

	res, err := h.service.List(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AnnouncementHandler) GetByID(c *gin.Context) {
	id, slug := httpx.IDOrSlug(c)

	var res *announcement.AnnouncementResponse
	var err error
	if slug != "" {
		res, err = h.service.GetBySlug(slug)
	} else {
		res, err = h.service.GetByID(id)
	}
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AnnouncementHandler) Update(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req announcement.UpdateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	updated, err := h.service.Update(id, userID, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *AnnouncementHandler) UpdateStatus(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	var req announcement.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	if err := h.service.UpdateStatus(id, userID, req.Status); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusOK)
}

func (h *AnnouncementHandler) Delete(c *gin.Context) {
	id, ok := httpx.ParseID(c)
	if !ok {
		return
	}

	userID, ok := httpx.RequireUserID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(id, userID); err != nil {
		httpx.HandleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func parseAnnouncementListQuery(c *gin.Context) (announcement.ListQuery, bool) {
	q := announcement.ListQuery{}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	q.Page = page
	q.Limit = limit

	if idsRaw := strings.TrimSpace(c.Query("ids")); idsRaw != "" {
		ids, ok := parseCommaSeparatedIDs(c, idsRaw)
		if !ok {
			return q, false
		}
		q.IDs = ids
	}

	sellerID, ok := httpx.ParseOptionalID(c, "sellerId")
	if !ok {
		return q, false
	}
	q.SellerID = sellerID

	q.Category = httpx.OptionalString(c, "category")
	q.Subcategory = httpx.OptionalString(c, "subcategory")
	q.Status = httpx.OptionalString(c, "status")
	q.Condition = httpx.OptionalString(c, "condition")
	q.PriceType = httpx.OptionalString(c, "priceType")
	q.CountryCode = httpx.OptionalString(c, "countryCode")
	q.City = httpx.OptionalString(c, "city")
	q.Search = httpx.OptionalString(c, "search")

	q.Sort = httpx.OptionalString(c, "sort")
	q.Order = httpx.OptionalString(c, "order")

	q.Experience = httpx.OptionalString(c, "experience")
	q.Qualification = httpx.OptionalString(c, "qualification")
	q.StudentSkillLevel = httpx.OptionalString(c, "studentSkillLevel")

	q.BallDiameter = httpx.OptionalString(c, "ballDiameter")
	q.BallMaterial = httpx.OptionalString(c, "ballMaterial")
	q.BallNumbering = httpx.OptionalString(c, "ballNumbering")
	q.CueBallColor = httpx.OptionalString(c, "cueBallColor")

	q.TableManufacturer = httpx.OptionalString(c, "tableManufacturer")
	q.TableSize = httpx.OptionalString(c, "tableSize")
	q.TableMaterial = httpx.OptionalString(c, "tableMaterial")
	q.TableFurnitureType = httpx.OptionalString(c, "tableFurnitureType")
	q.TableSlabThickness = httpx.OptionalString(c, "tableSlabThickness")

	q.AccessoryType = httpx.OptionalString(c, "accessoryType")
	q.FurnitureKind = httpx.OptionalString(c, "furnitureKind")

	q.CueCut = httpx.OptionalString(c, "cueCut")
	q.CueMaterial = httpx.OptionalString(c, "cueMaterial")
	q.CueComposition = httpx.OptionalString(c, "cueComposition")
	q.CueManufacturer = httpx.OptionalString(c, "cueManufacturer")

	priceMin, ok := parseOptionalFloat(c, "priceMin")
	if !ok {
		return q, false
	}
	q.PriceMin = priceMin

	priceMax, ok := parseOptionalFloat(c, "priceMax")
	if !ok {
		return q, false
	}
	q.PriceMax = priceMax

	announcement.NormalizeListQueryCategory(&q)

	return q, true
}

func parseCommaSeparatedIDs(c *gin.Context, raw string) ([]int64, bool) {
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ids должен быть списком положительных чисел через запятую"})
			return nil, false
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите хотя бы один корректный id"})
		return nil, false
	}
	return ids, true
}

func parseOptionalFloat(c *gin.Context, key string) (*float64, bool) {
	val := c.Query(key)
	if val == "" {
		return nil, true
	}

	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": key + " должен быть числом"})
		return nil, false
	}

	return &f, true
}
