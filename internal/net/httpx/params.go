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
		c.JSON(400, gin.H{"error": "invalid " + key})
		return 0, false
	}

	return id, true
}
