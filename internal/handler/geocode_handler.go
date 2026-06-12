package handler

import (
	geocode_dto "billiard-server/internal/dto/geocode"
	"billiard-server/internal/geocoding"
	"billiard-server/internal/net/httpx"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GeocodeHandler struct {
	client *geocoding.Client
}

func NewGeocodeHandler(client *geocoding.Client) *GeocodeHandler {
	return &GeocodeHandler{client: client}
}

func (h *GeocodeHandler) Geocode(c *gin.Context) {
	var req geocode_dto.Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": httpx.LocalizeBindError(err)})
		return
	}

	lat, lng, err := h.client.Geocode(c.Request.Context(), req.Address)
	if err != nil {
		httpx.HandleError(c, geocoding.MapToAppError(err))
		return
	}

	c.JSON(http.StatusOK, geocode_dto.Response{Lat: lat, Lng: lng})
}
