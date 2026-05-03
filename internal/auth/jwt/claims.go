package jwt

import (
	"github.com/golang-jwt/jwt/v5"
)

type JWClaims struct {
	UserID   int64  `json:"userId"`
	Role     string `json:"role"`
	UserType string `json:"userType"`
	// Type — тип токена: "access" | "refresh".
	Type string `json:"type"`
	jwt.RegisteredClaims
}
