package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-contrib/sessions"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	"github.com/n3xtchen/gin-3at/internal/service"
)

// MockUserService is a mock implementation of the UserService interface for testing purposes.
type MockUserService struct {
}

func (m *MockUserService) Register(user *e.User) error {
	// Mock implementation for testing
	if user.Username == "testuser" && user.Password == "password123" && user.Email == "testUser@mail.com" {
		return nil // Simulate successful registration
	}
	return &service.BizError{Code: 10003, Message: "User already exists"} // Simulate user already exists Error
}

func (m *MockUserService) ResetPassword(username, newPassword string) error {
	// Mock implementation for testing
	if username == "testuser" && newPassword == "newpassword123" {
		return nil // Simulate successful password reset
	}
	return &service.BizError{Code: 10005, Message: "User reset password failed"} // Simulate reset password Error
}

func (m *MockUserService) Login(username, password string) (*e.User, error) {
	// Mock implementation for testing
	if username == "testuser" && password == "password123" {
		return &e.User{
			Username: username,
			Password: password,
			Email:    "mail@mail.com",
		}, nil // Simulate successful Login
	} else {
		return nil, &service.BizError{Code: 10002, Message: "Invalid password"} // Simulate invalid password Error
	}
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
	t.Log("Response Body:", w.Body.String())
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
