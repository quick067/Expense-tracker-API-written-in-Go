package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(secretKey string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		requestHeader := c.GetHeader("Authorization")
		requestHeader = strings.TrimPrefix(requestHeader, "Bearer ")
		if requestHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "empty header"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(requestHeader, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("Unexpected signing method")
			}
			return []byte(secretKey), nil
		})
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing token"})
			c.Abort()
			return
		}
		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "no token claims found"})
			c.Abort()
			return
		}
		user_id := claims["user_id"]
		c.Set("user_id", user_id)
		c.Next()
	})
}
