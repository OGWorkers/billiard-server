package geo

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type GeoHandler struct {
	service *GeoService
}

func NewGeoHandler(service *GeoService) *GeoHandler {
	return &GeoHandler{service: service}
}

func (h *GeoHandler) GetCountries(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": h.service.GetCountries(),
	})
}

func (h *GeoHandler) GetCities(c *gin.Context) {
	country := c.Query("country")

	if country == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "country is required",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": h.service.GetCities(country),
	})
}
