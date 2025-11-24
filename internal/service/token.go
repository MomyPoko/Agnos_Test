package service

import (
	"agnos/internal/entities"
	"agnos/internal/interfaces"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	sign string
}

func NewTokenManager(secret_key string) interfaces.TokenManager {
	return &JWTManager{
		sign: secret_key,
	}
}

func (m *JWTManager) CreateToken(username, hospital string, duration time.Duration) (string, error) {
	claims := &entities.TokenClaim{
		Username: username,
		Hospital: hospital,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.sign))
}

func (m *JWTManager) VerifyToken(token string) (*entities.TokenClaim, error) {
	claims := &entities.TokenClaim{}

	decodedToken, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(m.sign), nil
	})

	if err != nil {
		return nil, err
	}

	if !decodedToken.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
