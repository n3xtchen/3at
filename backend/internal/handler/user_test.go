package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	"github.com/n3xtchen/gin-3at/internal/service"
)

// MockUserService is a mock implementation of the UserService interface for testing purposes.
type MockUserService struct {
	mergedGuestID  int
	mergedTargetID int
}

func (m *MockUserService) CreateGuest() (*e.User, error) {
	return &e.User{
		ID:       99,
		Username: "g_abc123def456",
		Email:    "g_abc123def456@guest.local",
		IsGuest:  true,
	}, nil
}

func (m *MockUserService) UpgradeGuest(guestID int, username, email, password string) (*e.User, error) {
	if guestID != 99 {
		return nil, service.ErrNotGuestAccount
	}
	if username == "taken" {
		return nil, service.ErrUserAlreadyExists
	}
	return &e.User{
		ID:       guestID,
		Username: username,
		Email:    email,
		IsGuest:  false,
	}, nil
}

func (m *MockUserService) MergeGuestToUser(guestID, targetUserID int) error {
	m.mergedGuestID = guestID
	m.mergedTargetID = targetUserID
	return nil
}

func (m *MockUserService) Register(user *e.User) error {
	// Mock implementation for testing
	if user.Username == "testuser" && user.Password == "password123" && user.Email == "testUser@mail.com" {
		return nil // Simulate successful registration
	}
	if user.Username == "dberror" {
		return errors.New("internal db connection lost")
	}
	if user.Username == "toolong" {
		return service.ErrPasswordTooLong
	}
	return service.ErrUserAlreadyExists
}

func (m *MockUserService) ResetPassword(username, newPassword string) error {
	// Mock implementation for testing
	if username == "testuser" && newPassword == "newpassword123" {
		return nil // Simulate successful password reset
	}
	return service.ErrUserResetPasswordFailed
}

func (m *MockUserService) Login(username, password string) (*e.User, error) {
	// Mock implementation for testing
	if username == "dberror" {
		return nil, errors.New("internal db timeout")
	}
	if username != "testuser" {
		return nil, service.ErrUserNotFound
	}
	if password == "password123" {
		return &e.User{
			Username: username,
			Password: password,
			Email:    "mail@mail.com",
		}, nil // Simulate successful Login
	}
	return nil, service.ErrInvalidPassword
}

func (m *MockUserService) GetByID(id int) (*e.User, error) {
	if id == 1 {
		return &e.User{ID: 1, Username: "testuser", Email: "mail@mail.com"}, nil
	}
	return nil, service.ErrUserNotFound
}

func (m *MockUserService) Logout(userID int) error {
	// Mock implementation for testing
	if userID > 0 {
		return nil // Simulate successful logout
	}
	return &service.BizError{Code: 10001, Message: "User not found"} // Simulate user not found Error
}

// Test RegisterUser tests the RegisterUser handler.
func TestUserHandler_RegisterUser(t *testing.T) {

	userHandler := NewUserHandler(&MockUserService{}) // Mock the service for testing

	w := httptest.NewRecorder()
	ctx := GetTestGinContext(w)

	data := map[string]interface{}{
		"username": "testuser",
		"password": "password123",
		"email":    "testUser@mail.com",
	}

	MockJsonPost(ctx, data)

	userHandler.RegisterUser(ctx)

	if w.Code != 201 {
		t.Errorf("Expected status code 201, got %d", w.Code)
	}
	if w.Body.String() != `{"message":"User registered successfully"}` {
		t.Errorf("Expected response body to be 'User registered successfully', got '%s'", w.Body.String())
	}
	t.Log("Response Body:", w.Body.String())
}

func TestUserHandler_LoginUser(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{}) // Mock the service for testing

	w := httptest.NewRecorder()
	ctx := GetTestGinContextWithSession(w)

	data := map[string]interface{}{
		"username": "testuser",
		"password": "password123",
	}

	MockJsonPost(ctx, data)

	userHandler.LoginUser(ctx)

	if w.Code != 200 {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	if w.Body.String() != `{"message":"User logged in successfully","user":{"id":0,"username":"testuser","email":"mail@mail.com"}}` {
		t.Errorf("Unexpected login response: '%s'", w.Body.String())
	}
	t.Log("Response Body:", w.Body.String())

}

func TestUserHandler_LogoutUser(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{}) // Mock the service for testing

	w := httptest.NewRecorder()
	ctx := GetTestGinContextWithSession(w)

	// Simulate setting userID in context
	session := sessions.Default(ctx)
	session.Set("userID", 1)
	session.Save()

	t.Log("Session before logout:", session.Get("userID"))

	userHandler.LogoutUser(ctx)

	if w.Code != 200 {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}
	if w.Body.String() != `{"message":"User logged out successfully"}` {
		t.Errorf("Expected response body to be 'User logged out successfully', got '%s'", w.Body.String())
	}

	var clearedCookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "mysession" {
			clearedCookie = c
		}
	}
	if clearedCookie == nil {
		t.Fatalf("expected Set-Cookie header for mysession on logout")
	}
	if clearedCookie.MaxAge >= 0 {
		t.Fatalf("expected logout cookie MaxAge < 0 to delete cookie, got %d", clearedCookie.MaxAge)
	}
	t.Log("Response Body:", w.Body.String())
}

func TestUserHandler_RegisterUser_ConflictReturns409(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{})

	w := httptest.NewRecorder()
	ctx := GetTestGinContext(w)
	MockJsonPost(ctx, map[string]interface{}{
		"username": "existinguser",
		"password": "password123",
		"email":    "existing@mail.com",
	})

	userHandler.RegisterUser(ctx)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate user, got %d (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "details") {
		t.Fatalf("expected no internal details field, got %s", w.Body.String())
	}
}

func TestUserHandler_LoginUser_InvalidCredentialsReturns401(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{})

	// Non-existent user
	wNotFound := httptest.NewRecorder()
	ctxNotFound := GetTestGinContextWithSession(wNotFound)
	MockJsonPost(ctxNotFound, map[string]interface{}{
		"username": "nonexistent",
		"password": "password123",
	})
	userHandler.LoginUser(ctxNotFound)

	if wNotFound.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for non-existent user, got %d (%s)", wNotFound.Code, wNotFound.Body.String())
	}

	// Wrong password
	wWrongPass := httptest.NewRecorder()
	ctxWrongPass := GetTestGinContextWithSession(wWrongPass)
	MockJsonPost(ctxWrongPass, map[string]interface{}{
		"username": "testuser",
		"password": "wrongpassword",
	})
	userHandler.LoginUser(ctxWrongPass)

	if wWrongPass.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d (%s)", wWrongPass.Code, wWrongPass.Body.String())
	}

	// Both responses should be identical to prevent username enumeration.
	if wNotFound.Body.String() != wWrongPass.Body.String() {
		t.Fatalf("expected identical generic error message for user not found and wrong password; got %q vs %q",
			wNotFound.Body.String(), wWrongPass.Body.String())
	}
	if strings.Contains(wWrongPass.Body.String(), "details") {
		t.Fatalf("expected no internal details field, got %s", wWrongPass.Body.String())
	}

	// Unexpected internal error returns 500 without leaking err.Error() or details.
	wInternal := httptest.NewRecorder()
	ctxInternal := GetTestGinContextWithSession(wInternal)
	MockJsonPost(ctxInternal, map[string]interface{}{
		"username": "dberror",
		"password": "password123",
	})
	userHandler.LoginUser(ctxInternal)

	if wInternal.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for unexpected error, got %d (%s)", wInternal.Code, wInternal.Body.String())
	}
	if strings.Contains(wInternal.Body.String(), "details") || strings.Contains(wInternal.Body.String(), "timeout") {
		t.Fatalf("expected internal error details not to be leaked, got %s", wInternal.Body.String())
	}
}

func TestUserHandler_ResetPassword(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		MockJsonPost(ctx, map[string]interface{}{
			"username":     "testuser",
			"old_password": "password123",
			"new_password": "newpassword123",
		})
		userHandler.ResetPassword(ctx)
		if w.Code != 401 {
			t.Fatalf("expected 401, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("mismatched username returns 403", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		MockJsonPost(ctx, map[string]interface{}{
			"username":     "otheruser",
			"old_password": "password123",
			"new_password": "newpassword123",
		})
		userHandler.ResetPassword(ctx)
		if w.Code != 403 {
			t.Fatalf("expected 403, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("wrong old password returns 400", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		MockJsonPost(ctx, map[string]interface{}{
			"username":     "testuser",
			"old_password": "wrongpassword",
			"new_password": "newpassword123",
		})
		userHandler.ResetPassword(ctx)
		if w.Code != 400 {
			t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
		}
	})

	t.Run("valid request returns 200", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContext(w)
		ctx.Set("userID", 1)
		MockJsonPost(ctx, map[string]interface{}{
			"username":     "testuser",
			"old_password": "password123",
			"new_password": "newpassword123",
		})
		userHandler.ResetPassword(ctx)
		if w.Code != 200 {
			t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
		}
	})
}

func TestUserHandler_CreateGuest(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{})

	w := httptest.NewRecorder()
	ctx := GetTestGinContextWithSession(w)
	userHandler.CreateGuest(ctx)

	if w.Code != 201 {
		t.Fatalf("expected 201, got %d (%s)", w.Code, w.Body.String())
	}
	expected := `{"message":"Guest session created","user":{"id":99,"username":"g_abc123def456","email":"g_abc123def456@guest.local","is_guest":true}}`
	if w.Body.String() != expected {
		t.Fatalf("expected %s, got %s", expected, w.Body.String())
	}
}

func TestUserHandler_UpgradeGuest(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{})

	t.Run("upgrades guest account successfully", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContextWithSession(w)
		ctx.Set("userID", 99)
		MockJsonPost(ctx, map[string]interface{}{
			"username": "newmember",
			"email":    "newmember@example.com",
			"password": "password123",
		})
		userHandler.UpgradeGuest(ctx)

		if w.Code != 200 {
			t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
		}
		expected := `{"message":"Account upgraded successfully","user":{"id":99,"username":"newmember","email":"newmember@example.com"}}`
		if w.Body.String() != expected {
			t.Fatalf("expected %s, got %s", expected, w.Body.String())
		}
	})

	t.Run("duplicate username returns 409", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx := GetTestGinContextWithSession(w)
		ctx.Set("userID", 99)
		MockJsonPost(ctx, map[string]interface{}{
			"username": "taken",
			"email":    "taken@example.com",
			"password": "password123",
		})
		userHandler.UpgradeGuest(ctx)

		if w.Code != 409 {
			t.Fatalf("expected 409, got %d (%s)", w.Code, w.Body.String())
		}
	})
}

func TestUserHandler_LoginMergesGuestSession(t *testing.T) {
	mockSvc := &MockUserService{}
	userHandler := NewUserHandler(mockSvc)

	w := httptest.NewRecorder()
	ctx := GetTestGinContextWithSession(w)
	session := sessions.Default(ctx)
	session.Set("userID", 99)
	session.Set("isGuest", true)
	if err := session.Save(); err != nil {
		t.Fatalf("failed to save guest session: %v", err)
	}

	MockJsonPost(ctx, map[string]interface{}{
		"username": "testuser",
		"password": "password123",
	})
	userHandler.LoginUser(ctx)

	if w.Code != 200 {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
	if mockSvc.mergedGuestID != 99 {
		t.Fatalf("expected MergeGuestToUser to be called with guestID 99, got %d", mockSvc.mergedGuestID)
	}
	if isGuest, _ := sessions.Default(ctx).Get("isGuest").(bool); isGuest {
		t.Fatalf("expected session isGuest to be false after login")
	}
}

func TestUserHandler_LogoutUsesConfiguredEnv(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	userHandler := NewUserHandlerWithEnv(&MockUserService{}, "production")

	w := httptest.NewRecorder()
	ctx := GetTestGinContextWithSession(w)
	session := sessions.Default(ctx)
	session.Set("userID", 1)
	if err := session.Save(); err != nil {
		t.Fatalf("failed to save session: %v", err)
	}

	userHandler.LogoutUser(ctx)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}

	var clearedCookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "mysession" {
			clearedCookie = c
		}
	}
	if clearedCookie == nil {
		t.Fatalf("expected Set-Cookie header for mysession on logout")
	}
	if clearedCookie.MaxAge >= 0 || !clearedCookie.Secure {
		t.Fatalf("expected Secure=true and MaxAge<0 from injected production env, got Secure=%v MaxAge=%d",
			clearedCookie.Secure, clearedCookie.MaxAge)
	}
}

func TestUserHandler_RegisterPasswordTooLongReturns400(t *testing.T) {
	userHandler := NewUserHandler(&MockUserService{})

	w := httptest.NewRecorder()
	ctx := GetTestGinContext(w)
	MockJsonPost(ctx, map[string]interface{}{
		"username": "toolong",
		"password": "password123",
		"email":    "toolong@mail.com",
	})

	userHandler.RegisterUser(ctx)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for ErrPasswordTooLong, got %d (%s)", w.Code, w.Body.String())
	}
}
