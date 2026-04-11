package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

func ParseOptionalID(c *gin.Context, key string) (*int64, bool) {
	val := c.Query(key)
	if val == "" {
		return nil, true
	}

	id, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": key + " must be a number"})
		return nil, false
	}

	return &id, true
}
