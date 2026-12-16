package router

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	"github.com/n3xtchen/gin-3at/internal/handler"
	shared "github.com/n3xtchen/gin-3at/internal/infrastructure/shared"
)

type stubUserService struct{}

func (s *stubUserService) Register(user *e.User) error { return nil }
func (s *stubUserService) CreateGuest() (*e.User, error) {
	return &e.User{
		ID:       101,
		Username: "g_testguest",
		Email:    "g_testguest@guest.local",
		IsGuest:  true,
	}, nil
}
func (s *stubUserService) UpgradeGuest(guestID int, username, email, password string) (*e.User, error) {
	return nil, nil
}
func (s *stubUserService) MergeGuestToUser(guestID, targetUserID int) error { return nil }
func (s *stubUserService) ResetPassword(username, newPassword string) error  { return nil }
func (s *stubUserService) Login(username, password string) (*e.User, error) {
	return &e.User{ID: 1, Username: username, Email: "user@example.com"}, nil
}
func (s *stubUserService) GetByID(id int) (*e.User, error) { return nil, nil }
func (s *stubUserService) Logout(userID int) error         { return nil }

func TestParseTrustedProxies(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{"", []string{"127.0.0.1"}},
		{"   ,  ", []string{"127.0.0.1"}},
		{"127.0.0.1", []string{"127.0.0.1"}},
		{"::1, fd00::/8", []string{"::1", "fd00::/8"}},
		{"127.0.0.1, 10.0.0.0/8 , 172.16.0.1", []string{"127.0.0.1", "10.0.0.0/8", "172.16.0.1"}},
	}

	for _, tc := range cases {
		got := ParseTrustedProxies(tc.raw)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("ParseTrustedProxies(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func newTestRouter(t *testing.T, env string, maxAge int, trustedProxies string) *gin.Engine {
	t.Helper()
	t.Setenv("APP_ENV", env)
	t.Setenv("TRUSTED_PROXIES", trustedProxies)

	store := cookie.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	shared.ConfigureSessionStore(store, shared.BuildSessionOptions(env, maxAge))
	session := shared.NewCookieSession("session", store)

	userHandler := handler.NewUserHandler(&stubUserService{})
	return SetupRouter(
		session.MiddleWares(),
		userHandler,
		&handler.OrderHandler{},
		&handler.CategoryHandler{},
		&handler.ProductHandler{},
		&handler.CartHandler{},
		&handler.FavoriteHandler{},
		&handler.PaymentHandler{},
	)
}

func TestSessionCookieAttributesOnGuestCreation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		env        string
		maxAge     int
		wantSecure bool
	}{
		{env: "development", maxAge: 3600, wantSecure: false},
		{env: "production", maxAge: 604800, wantSecure: true},
		{env: "  PRODUCTION  ", maxAge: 7200, wantSecure: true},
	} {
		t.Run(tc.env, func(t *testing.T) {
			r := newTestRouter(t, tc.env, tc.maxAge, "127.0.0.1")

			req := httptest.NewRequest(http.MethodPost, "/api/v1/users/guest", nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != http.StatusCreated {
				t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
			}

			setCookie := rec.Header().Get("Set-Cookie")
			if setCookie == "" {
				t.Fatalf("expected Set-Cookie header to be present")
			}
			if !strings.Contains(setCookie, "HttpOnly") {
				t.Fatalf("expected Set-Cookie to contain HttpOnly, got %q", setCookie)
			}
			if !strings.Contains(setCookie, "SameSite=Lax") {
				t.Fatalf("expected Set-Cookie to contain SameSite=Lax, got %q", setCookie)
			}
			if !strings.Contains(setCookie, "Path=/") {
				t.Fatalf("expected Set-Cookie to contain Path=/, got %q", setCookie)
			}
			if tc.wantSecure && !strings.Contains(setCookie, "Secure") {
				t.Fatalf("expected Set-Cookie to contain Secure in production, got %q", setCookie)
			}
			if !tc.wantSecure && strings.Contains(setCookie, "Secure") {
				t.Fatalf("expected Set-Cookie not to contain Secure in development, got %q", setCookie)
			}

			var sessionCookie *http.Cookie
			for _, c := range rec.Result().Cookies() {
				if c.Name == "session" {
					sessionCookie = c
					break
				}
			}
			if sessionCookie == nil {
				t.Fatalf("expected 'session' cookie in rec.Result().Cookies()")
			}
			if sessionCookie.MaxAge != tc.maxAge {
				t.Fatalf("expected cookie MaxAge=%d, got %d", tc.maxAge, sessionCookie.MaxAge)
			}
			if sessionCookie.Path != "/" {
				t.Fatalf("expected cookie Path='/', got %q", sessionCookie.Path)
			}
			if !sessionCookie.HttpOnly {
				t.Fatalf("expected cookie HttpOnly=true")
			}
			if sessionCookie.SameSite != http.SameSiteLaxMode {
				t.Fatalf("expected cookie SameSite=Lax, got %v", sessionCookie.SameSite)
			}
			if sessionCookie.Secure != tc.wantSecure {
				t.Fatalf("expected cookie Secure=%v, got %v", tc.wantSecure, sessionCookie.Secure)
			}
		})
	}
}

func TestSwaggerRouteByEnvironment(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		env        string
		wantStatus int
	}{
		{env: "development", wantStatus: http.StatusOK},
		{env: "production", wantStatus: http.StatusNotFound},
		{env: "  PRODUCTION  ", wantStatus: http.StatusNotFound},
	} {
		t.Run(tc.env, func(t *testing.T) {
			r := newTestRouter(t, tc.env, 604800, "127.0.0.1")
			req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("GET /swagger/index.html in env=%q: got status %d, want %d", tc.env, rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestClientIPWithTrustedProxies(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := newTestRouter(t, "production", 604800, "127.0.0.1, 10.0.0.0/8")
	r.GET("/test-client-ip", func(c *gin.Context) {
		c.String(http.StatusOK, c.ClientIP())
	})

	cases := []struct {
		name       string
		remoteAddr string
		xff        string
		wantIP     string
	}{
		{
			name:       "trusted exact IP uses X-Forwarded-For",
			remoteAddr: "127.0.0.1:12345",
			xff:        "203.0.113.9",
			wantIP:     "203.0.113.9",
		},
		{
			name:       "trusted CIDR uses X-Forwarded-For",
			remoteAddr: "10.1.2.3:54321",
			xff:        "203.0.113.10",
			wantIP:     "203.0.113.10",
		},
		{
			name:       "untrusted proxy ignores spoofed X-Forwarded-For",
			remoteAddr: "198.51.100.10:12345",
			xff:        "203.0.113.9",
			wantIP:     "198.51.100.10",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/test-client-ip", nil)
			req.RemoteAddr = tc.remoteAddr
			if tc.xff != "" {
				req.Header.Set("X-Forwarded-For", tc.xff)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", rec.Code)
			}
			if got := rec.Body.String(); got != tc.wantIP {
				t.Fatalf("ClientIP() = %q, want %q", got, tc.wantIP)
			}
		})
	}
}

func TestSetupRouterRejectsInvalidTrustedProxies(t *testing.T) {
	gin.SetMode(gin.TestMode)

	store := cookie.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	shared.ConfigureSessionStore(store, shared.BuildSessionOptions("development", 604800))
	session := shared.NewCookieSession("session", store)
	userHandler := handler.NewUserHandler(&stubUserService{})

	t.Run("SetupRouterWithOptions returns error", func(t *testing.T) {
		_, err := SetupRouterWithOptions(
			RouterOptions{Env: "development", TrustedProxies: "not-an-ip"},
			session.MiddleWares(),
			userHandler,
			&handler.OrderHandler{},
			&handler.CategoryHandler{},
			&handler.ProductHandler{},
			&handler.CartHandler{},
			&handler.FavoriteHandler{},
			&handler.PaymentHandler{},
		)
		if err == nil {
			t.Fatalf("expected error for invalid TRUSTED_PROXIES, got nil")
		}
	})

	t.Run("SetupRouter panics instead of swallowing error", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("TRUSTED_PROXIES", "not-an-ip")
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected SetupRouter to panic on invalid TRUSTED_PROXIES")
			}
		}()
		SetupRouter(
			session.MiddleWares(),
			userHandler,
			&handler.OrderHandler{},
			&handler.CategoryHandler{},
			&handler.ProductHandler{},
			&handler.CartHandler{},
			&handler.FavoriteHandler{},
			&handler.PaymentHandler{},
		)
	})
}

func TestHealthzRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := newTestRouter(t, "production", 604800, "127.0.0.1")
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 for /healthz, got %d", rec.Code)
	}
}
