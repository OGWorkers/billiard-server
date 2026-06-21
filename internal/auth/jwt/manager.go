package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Manager struct {
	secret []byte
}

func NewManager(secret string) *Manager {
	return &Manager{secret: []byte(secret)}
}

func (m *Manager) GenerateAccess(userID int64, role, userType string, ttl time.Duration) (string, error) {
	return m.generate(userID, role, userType, "access", ttl)
}

func (m *Manager) GenerateRefresh(userID int64, role, userType string, ttl time.Duration) (string, error) {
	return m.generate(userID, role, userType, "refresh", ttl)
}

// Generate выдаёт access-токен (например для админ-входа).
func (m *Manager) Generate(userID int64, role, userType string, ttl time.Duration) (string, error) {
	return m.GenerateAccess(userID, role, userType, ttl)
}

func (m *Manager) generate(userID int64, role, userType, typ string, ttl time.Duration) (string, error) {
	claims := JWClaims{
		UserID:   userID,
		Role:     role,
		UserType: userType,
		Type:     typ,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *Manager) Parse(tokenStr string) (*JWClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &JWClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return m.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWClaims)
	if !ok || !token.Valid {
		return nil, err
	}

	return claims, nil
}
