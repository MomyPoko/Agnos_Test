package entities

import "github.com/golang-jwt/jwt/v5"

type TokenClaim struct {
	Username string `json:"username"`
	Hospital string `json:"hospital"`
	jwt.RegisteredClaims
}