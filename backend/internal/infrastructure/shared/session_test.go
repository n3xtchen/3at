package shared

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-contrib/sessions/cookie"
)

func TestBuildSessionOptions(t *testing.T) {
	for _, env := range []string{"production", "PRODUCTION", "  Production  "} {
		t.Run("production enforces Secure HttpOnly SameSiteLax: "+env, func(t *testing.T) {
			opts := BuildSessionOptions(env, 604800)
			if opts.Path != "/" {
				t.Fatalf("expected Path='/', got %q", opts.Path)
			}
			if opts.MaxAge != 604800 {
				t.Fatalf("expected MaxAge=604800, got %d", opts.MaxAge)
			}
			if !opts.HttpOnly {
				t.Fatalf("expected HttpOnly=true in production")
			}
			if !opts.Secure {
				t.Fatalf("expected Secure=true in production for env=%q", env)
			}
			if opts.SameSite != http.SameSiteLaxMode {
				t.Fatalf("expected SameSite=Lax, got %v", opts.SameSite)
			}
		})
	}

	for _, env := range []string{"development", "staging", ""} {
		t.Run("non-production keeps Secure false: "+env, func(t *testing.T) {
			opts := BuildSessionOptions(env, 3600)
			if opts.Path != "/" {
				t.Fatalf("expected Path='/', got %q", opts.Path)
			}
			if opts.MaxAge != 3600 {
				t.Fatalf("expected MaxAge=3600, got %d", opts.MaxAge)
			}
			if !opts.HttpOnly {
				t.Fatalf("expected HttpOnly=true")
			}
			if opts.Secure {
				t.Fatalf("expected Secure=false for env=%q", env)
			}
			if opts.SameSite != http.SameSiteLaxMode {
				t.Fatalf("expected SameSite=Lax, got %v", opts.SameSite)
			}
		})
	}
}

func TestConfigureSessionStoreSyncsCodecMaxAge(t *testing.T) {
	ConfigureSessionStore(nil, BuildSessionOptions("development", 60))

	store := cookie.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	opts := BuildSessionOptions("  PRODUCTION  ", 1)
	ConfigureSessionStore(store, opts)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	sess, err := store.Get(req, "session")
	if err != nil {
		t.Fatalf("initial store.Get failed: %v", err)
	}
	sess.Values["user_id"] = 42
	if err := sess.Save(req, rec); err != nil {
		t.Fatalf("sess.Save failed: %v", err)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}
	if cookies[0].MaxAge != 1 {
		t.Fatalf("expected cookie MaxAge=1, got %d", cookies[0].MaxAge)
	}
	if !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected cookie attributes: %+v", cookies[0])
	}

	// Within TTL, cookie decodes cleanly.
	validReq := httptest.NewRequest(http.MethodGet, "/", nil)
	validReq.AddCookie(cookies[0])
	decoded, err := store.Get(validReq, "session")
	if err != nil {
		t.Fatalf("expected cookie to decode within TTL, got err: %v", err)
	}
	if decoded.IsNew || decoded.Values["user_id"] != 42 {
		t.Fatalf("expected existing session with user_id=42, got IsNew=%v Values=%v", decoded.IsNew, decoded.Values)
	}

	// Wait past 1s TTL so gorilla/securecookie rejects the expired timestamp.
	time.Sleep(2100 * time.Millisecond)

	expiredReq := httptest.NewRequest(http.MethodGet, "/", nil)
	expiredReq.AddCookie(cookies[0])
	expiredSess, err := store.Get(expiredReq, "session")
	if err == nil {
		t.Fatalf("expected expired cookie to fail server-side codec TTL check, got nil error (Values=%v)", expiredSess.Values)
	}
	if !expiredSess.IsNew {
		t.Fatalf("expected expired session to be treated as new")
	}
}

func TestDeriveSessionKeys(t *testing.T) {
	auth1, enc1 := DeriveSessionKeys("super-secret-value")
	if len(auth1) != 32 || len(enc1) != 32 {
		t.Fatalf("expected 32-byte auth and enc keys, got %d and %d", len(auth1), len(enc1))
	}
	if bytes.Equal(auth1, enc1) {
		t.Fatalf("expected authKey and encKey to be distinct")
	}

	auth2, enc2 := DeriveSessionKeys("super-secret-value")
	if !bytes.Equal(auth1, auth2) || !bytes.Equal(enc1, enc2) {
		t.Fatalf("expected deterministic key derivation for identical secrets")
	}

	authOther, encOther := DeriveSessionKeys("another-secret-value")
	if bytes.Equal(auth1, authOther) || bytes.Equal(enc1, encOther) {
		t.Fatalf("expected different secrets to derive different keys")
	}
}

func TestNewEncryptedCookieStoreEncryptsPayload(t *testing.T) {
	secret := "0123456789abcdef0123456789abcdef"
	store := NewEncryptedCookieStore(secret)
	ConfigureSessionStore(store, BuildSessionOptions("development", 3600))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	sess, err := store.Get(req, "session")
	if err != nil {
		t.Fatalf("store.Get failed: %v", err)
	}
	const marker = "sensitive-session-marker-xyz"
	sess.Values["marker"] = marker
	sess.Values["userID"] = 77
	if err := sess.Save(req, rec); err != nil {
		t.Fatalf("sess.Save failed: %v", err)
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}

	// Base64-decoding the outer cookie (and inner pipe-separated value) must not reveal plaintext.
	rawVal := cookies[0].Value
	if strings.Contains(rawVal, marker) {
		t.Fatalf("raw cookie value must not contain plaintext marker")
	}
	if decodedOuter, err := base64.URLEncoding.DecodeString(rawVal); err == nil {
		if strings.Contains(string(decodedOuter), marker) {
			t.Fatalf("outer base64-decoded cookie must not contain plaintext marker")
		}
		parts := strings.Split(string(decodedOuter), "|")
		if len(parts) >= 2 {
			if decodedInner, err := base64.URLEncoding.DecodeString(parts[1]); err == nil {
				if strings.Contains(string(decodedInner), marker) {
					t.Fatalf("encrypted cookie payload must not contain plaintext marker")
				}
			}
		}
	}

	// Round-trip decode with the same store succeeds.
	readReq := httptest.NewRequest(http.MethodGet, "/", nil)
	readReq.AddCookie(cookies[0])
	decoded, err := store.Get(readReq, "session")
	if err != nil {
		t.Fatalf("expected encrypted cookie to decode with matching store, got %v", err)
	}
	if decoded.Values["marker"] != marker || decoded.Values["userID"] != 77 {
		t.Fatalf("unexpected decoded session values: %+v", decoded.Values)
	}

	// Decoding with a different secret must fail.
	otherStore := NewEncryptedCookieStore("different-secret-0123456789abcdef")
	otherReq := httptest.NewRequest(http.MethodGet, "/", nil)
	otherReq.AddCookie(cookies[0])
	if _, err := otherStore.Get(otherReq, "session"); err == nil {
		t.Fatalf("expected cookie encrypted with another secret to fail verification")
	}
}
