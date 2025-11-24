package interfaces

import (
	"agnos/internal/entities"
	"time"
)

type TokenManager interface {
	CreateToken(username, hospital string, duration time.Duration) (string, error)
	VerifyToken(token string) (*entities.TokenClaim, error)
}