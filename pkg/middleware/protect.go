package middleware

import (
	"agnos/internal/interfaces"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func Authorize(tokenManager interfaces.TokenManager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token from user is not provided"})
			ctx.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		tokenString = strings.TrimSpace(tokenString)


		claims, err := tokenManager.VerifyToken(tokenString)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			ctx.Abort()
			return
		}

		ctx.Set("username", claims.Username)
		ctx.Set("hospital", claims.Hospital)

		ctx.Next()
	}
}