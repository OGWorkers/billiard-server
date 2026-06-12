package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParseID(c *gin.Context) (int64, bool) {
	return ParseIDParam(c, "id")
}

func ParseIDParam(c *gin.Context, key string) (int64, bool) {
	idStr := c.Param(key)

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Некорректный параметр: " + key})
		return 0, false
	}

	return id, true
}

// IDOrSlug — пытается разобрать :id как число; если не вышло, возвращает значение как slug.
// Используется на публичных GET-роутах, где допустимо лукапить и по id, и по SEO-slug.
func IDOrSlug(c *gin.Context) (int64, string) {
	raw := c.Param("id")
	if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return id, ""
	}
	return 0, raw
}
