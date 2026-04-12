package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

var ErrForbidden = errors.New("forbidden")
var ErrUnauthorized = errors.New("unauthorized")

func UpdateErrors(c *gin.Context, err error) {
	switch err {
	case ErrForbidden:
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	case ErrUnauthorized:
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}
