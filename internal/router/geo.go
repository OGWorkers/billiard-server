package router

import (
	"billiard-server/internal/geo"

	"github.com/gin-gonic/gin"
)

func RegisterGeoRoutes(api *gin.RouterGroup, h *geo.GeoHandler) {
	geo := api.Group("/geo")

	geo.GET("/countries", h.GetCountries)
	geo.GET("/cities", h.GetCities)
}
