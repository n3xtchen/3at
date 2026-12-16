package shared

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	"github.com/n3xtchen/gin-3at/internal/config"
)

const (
	DefaultKey = "session-3at"
)

// BuildSessionOptions builds cookie session options based on runtime environment and maxAge.
func BuildSessionOptions(env string, maxAge int) sessions.Options {
	return sessions.Options{
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   config.IsProduction(env),
		SameSite: http.SameSiteLaxMode,
	}
}

// ConfigureSessionStore applies cookie session options to store and syncs the
// underlying gorilla/securecookie codec MaxAge so server-side TTL matches opts.MaxAge.
func ConfigureSessionStore(store cookie.Store, opts sessions.Options) {
	if store == nil {
		return
	}
	store.Options(opts)
	if maxAgeSetter, ok := store.(interface{ MaxAge(int) }); ok {
		maxAgeSetter.MaxAge(opts.MaxAge)
	}
}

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
