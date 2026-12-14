package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"clean-code/internal/adapter/http/response"
	"clean-code/internal/domain"
)

// UserIDContextKey is the Gin context key storing the authenticated user's ID.
const UserIDContextKey = "userID"

// JWTAuth returns a Gin middleware that validates the Bearer JWT token
// via domain.TokenProvider and injects the authenticated userID into the context.
func JWTAuth(tokenProvider domain.TokenProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.AbortError(c, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.AbortError(c, http.StatusUnauthorized, "invalid authorization header format")
			return
		}

		userID, err := tokenProvider.ValidateToken(strings.TrimSpace(parts[1]))
		if err != nil {
			response.AbortError(c, http.StatusUnauthorized, domain.ErrInvalidToken.Error())
			return
		}

		c.Set(UserIDContextKey, userID)
		c.Next()
	}
}
