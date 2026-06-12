package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParseOptionalID(c *gin.Context, key string) (*int64, bool) {
	val := c.Query(key)
	if val == "" {
		return nil, true
	}

	id, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": key + " должен быть числом"})
		return nil, false
	}

	return &id, true
}

func OptionalString(c *gin.Context, key string) *string {
	value := c.Query(key)
	if value == "" {
		return nil
	}

	return &value
}
