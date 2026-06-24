package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	userGateways "paste-bin-go/src/user/domain/gateways"
)

func Auth(tokenGateway userGateways.TokenGateway) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := tokenGateway.Verify(tokenStr)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		ctx.Set("userID", claims.UserID)
		ctx.Next()
	}
}
