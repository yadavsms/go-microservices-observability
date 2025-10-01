package middleware

import (
	"auth-service/jwt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const UserContextKey = "username"

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is required"})
			c.Abort()
			return
		}

		token = strings.TrimPrefix(token, "Bearer ")
		username, err := jwt.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		c.Set(UserContextKey, username)
		c.Next()

	}
}
