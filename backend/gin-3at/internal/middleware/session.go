package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

const (
	DefaultKey = "session-3at"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := sessions.Default(c).Get("userID")
		if userID == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		id, ok := userID.(int)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
			c.Abort()
			return
		}

		c.Set("userID", id)
		c.Next()
	}
}
