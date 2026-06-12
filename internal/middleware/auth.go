package middleware

import (
	"net/http"
	"strings"

	"billiard-server/internal/auth/abilities"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/domain"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(jwtManager *jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Отсутствует токен авторизации"})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := jwtManager.Parse(tokenStr)
		if err != nil || claims.Type != "access" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Сессия истекла. Войдите снова."})
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("userType", claims.UserType)

		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		if role != string(domain.RoleAdmin) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Недостаточно прав для выполнения этого действия"})
			return
		}
		c.Next()
	}
}

func RequireAbility(ability abilities.Ability) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		userType, _ := c.Get("userType")

		roleStr, _ := role.(string)
		userTypeStr, _ := userType.(string)

		if !abilities.Can(domain.UserType(userTypeStr), domain.UserRole(roleStr), ability) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Недостаточно прав для выполнения этого действия"})
			return
		}

		c.Next()
	}
}
