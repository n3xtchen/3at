package shared

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

const (
	DefaultKey = "session-3at"
)

type CookieSession struct {
	session gin.HandlerFunc
}

// NewCookieSession creates a new CookieSession instance.
func NewCookieSession(name string, store cookie.Store) *CookieSession {
	session := sessions.Sessions(name, store)
	return &CookieSession{
		session: session,
	}
}

func (s *CookieSession) MiddleWares() []gin.HandlerFunc {
	// The session middleware is request-safe. Do not store the current
	// *gin.Context on a process-wide session object; concurrent requests would
	// otherwise overwrite it and save data to the wrong request.
	return []gin.HandlerFunc{s.session}
}
