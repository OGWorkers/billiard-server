package jwt

import (
	"github.com/golang-jwt/jwt/v5"
)

type JWClaims struct {
	UserID int64 `json:"userId"`
	// Role   string `json:"role"`
	Type string `json:"type"`
	jwt.RegisteredClaims
}
