package httpx

import "github.com/gin-gonic/gin"

type ContextKey string

const UserIDKey ContextKey = "userID"

func GetUserID(c *gin.Context) (int64, bool) {
	val, exists := c.Get(UserIDKey)
	if !exists {
		return 0, false
	}

	id, ok := val.(int64)
	if !ok {
		return 0, false
	}

	return id, true
}

func RequireUserID(c *gin.Context) (int64, bool) {
	userID, ok := GetUserID(c)
	if !ok {
		HandleError(c, ErrUnAuth())
		return 0, false
	}

	return userID, true
}
