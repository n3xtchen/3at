package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

const (
	DefaultKey = "session-3at"
)

func extractSessionUser(c *gin.Context) (int, bool, bool) {
	session := sessions.Default(c)
	userID := session.Get("userID")
	if userID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		c.Abort()
		return 0, false, false
	}

	id, ok := userID.(int)
	if !ok || id <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		c.Abort()
		return 0, false, false
	}

	isGuest, _ := session.Get("isGuest").(bool)
	return id, isGuest, true
}

// GuestOrAuthRequired allows both guest sessions and registered user sessions.
func GuestOrAuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, isGuest, ok := extractSessionUser(c)
		if !ok {
			return
		}

		c.Set("userID", id)
		c.Set("isGuest", isGuest)
		c.Next()
	}
}

// AuthRequired requires a registered (non-guest) user session.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, isGuest, ok := extractSessionUser(c)
		if !ok {
			return
		}
		if isGuest {
			c.JSON(http.StatusForbidden, gin.H{"error": "Registered account required"})
			c.Abort()
			return
		}

		c.Set("userID", id)
		c.Set("isGuest", false)
		c.Next()
	}
}
