package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

var (
	LoginCookie []*http.Cookie
)

func TestUserIntegration(t *testing.T) {

	t.Logf("Test User Integration")

	// Test Register User
	registerData := map[string]string{
		"username": "testuser",
		"password": "password123",
		"email":    "mail@mail.com",
	}

	jsonRegisterBody, _ := json.Marshal(registerData)
	reqRegister, _ := http.NewRequest("POST", "/api/v1/users/register", bytes.NewBuffer(jsonRegisterBody))
	reqRegister.Header.Set("Content-Type", "application/json")
	respRegister := httptest.NewRecorder()
	r.ServeHTTP(respRegister, reqRegister)
	if respRegister.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", respRegister.Code)
	}
	t.Logf("Register Response: %s", respRegister.Body.String())
}

func TestUserHandler_LoginUser(t *testing.T) {
	// Test Login User
	loginData := map[string]string{
		"username": "testuser",
		"password": "password123",
	}

	jsonLoginBody, _ := json.Marshal(loginData)
	reqLogin, _ := http.NewRequest("POST", "/api/v1/users/login", bytes.NewBuffer(jsonLoginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	respLogin := httptest.NewRecorder()
	r.ServeHTTP(respLogin, reqLogin)
	if respLogin.Code != http.StatusOK {
		t.Logf("Login Response: %s", respLogin.Body.String())
		t.Fatalf("expected status 200, got %d", respLogin.Code)
	}

	LoginCookie = respLogin.Result().Cookies() // Store the login cookie for logout test
	t.Logf("Login Response: %s", respLogin.Body.String())
}

func TestUserHandler_LogoutUser(t *testing.T) {
	// Test Logout User
	logoutReq, _ := http.NewRequest("GET", "/api/v1/users/logout", nil)
	// Add the login cookie to the Request
	for _, cookie := range LoginCookie {
		logoutReq.AddCookie(cookie)
	}
	respLogout := httptest.NewRecorder()
	r.ServeHTTP(respLogout, logoutReq)
	if respLogout.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", respLogout.Code)
	}
	if respLogout.Body.String() != `{"message":"User logged out successfully"}` {
		t.Errorf("Expected response body to be 'User logged out successfully', got '%s'", respLogout.Body.String())
	}

	t.Logf("Logout Response: %s", respLogout.Body.String())
}

func TestUserResetPassword_AuthAndOwnership(t *testing.T) {
	// 1. Old GET route must not exist / must not reset password unauthenticated
	reqGet, _ := http.NewRequest("GET", "/api/v1/user/reset_password", nil)
	respGet := httptest.NewRecorder()
	r.ServeHTTP(respGet, reqGet)
	if respGet.Code == http.StatusOK {
		t.Fatalf("expected GET /api/v1/user/reset_password to be disallowed, got 200")
	}

	// 2. Unauthenticated POST must return 401
	body, _ := json.Marshal(map[string]string{
		"username":     "testuser",
		"old_password": "password123",
		"new_password": "newpassword123",
	})
	reqUnauth, _ := http.NewRequest("POST", "/api/v1/user/reset_password", bytes.NewBuffer(body))
	reqUnauth.Header.Set("Content-Type", "application/json")
	respUnauth := httptest.NewRecorder()
	r.ServeHTTP(respUnauth, reqUnauth)
	if respUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated POST, got %d (%s)", respUnauth.Code, respUnauth.Body.String())
	}

	// Login as testuser
	loginBody, _ := json.Marshal(map[string]string{
		"username": "testuser",
		"password": "password123",
	})
	reqLogin, _ := http.NewRequest("POST", "/api/v1/users/login", bytes.NewBuffer(loginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	respLogin := httptest.NewRecorder()
	r.ServeHTTP(respLogin, reqLogin)
	if respLogin.Code != http.StatusOK {
		t.Fatalf("expected login 200, got %d (%s)", respLogin.Code, respLogin.Body.String())
	}
	cookies := respLogin.Result().Cookies()

	// 3. Authenticated user cannot reset another user's password
	otherBody, _ := json.Marshal(map[string]string{
		"username":     "otheruser",
		"old_password": "password123",
		"new_password": "newpassword123",
	})
	reqOther, _ := http.NewRequest("POST", "/api/v1/user/reset_password", bytes.NewBuffer(otherBody))
	reqOther.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		reqOther.AddCookie(cookie)
	}
	respOther := httptest.NewRecorder()
	r.ServeHTTP(respOther, reqOther)
	if respOther.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for resetting another user, got %d (%s)", respOther.Code, respOther.Body.String())
	}

	// 4. Authenticated user can reset own password with valid old_password
	selfBody, _ := json.Marshal(map[string]string{
		"username":     "testuser",
		"old_password": "password123",
		"new_password": "newpassword123",
	})
	reqSelf, _ := http.NewRequest("POST", "/api/v1/user/reset_password", bytes.NewBuffer(selfBody))
	reqSelf.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		reqSelf.AddCookie(cookie)
	}
	respSelf := httptest.NewRecorder()
	r.ServeHTTP(respSelf, reqSelf)
	if respSelf.Code != http.StatusOK {
		t.Fatalf("expected 200 for resetting own password, got %d (%s)", respSelf.Code, respSelf.Body.String())
	}
}
