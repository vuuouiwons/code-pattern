package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"service-repository-controller/pkg/response"
)

// ContextUserIDKey is the Gin context key storing the authenticated user's ID.
const ContextUserIDKey = "userID"

// TokenValidator validates a bearer JWT and returns the associated user ID.
type TokenValidator interface {
	ValidateToken(tokenString string) (uint, error)
}

// JWTAuth validates the Authorization Bearer token and injects userID into Gin context.
func JWTAuth(validator TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			response.AbortWithError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authorization header is required")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.AbortWithError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authorization header must be in the format 'Bearer <token>'")
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		if tokenString == "" {
			response.AbortWithError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Bearer token is empty")
			return
		}

		userID, err := validator.ValidateToken(tokenString)
		if err != nil {
			response.AbortWithError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token")
			return
		}

		c.Set(ContextUserIDKey, userID)
		c.Next()
	}
}
