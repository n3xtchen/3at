package handler

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"github.com/n3xtchen/gin-3at/internal/dto"
	shared "github.com/n3xtchen/gin-3at/internal/infrastructure/shared"
	"github.com/n3xtchen/gin-3at/internal/service"
)

type UserHandler struct {
	Service service.UserService
	env     string
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return NewUserHandlerWithEnv(userService, os.Getenv("APP_ENV"))
}

func NewUserHandlerWithEnv(userService service.UserService, env string) *UserHandler {
	return &UserHandler{
		Service: userService,
		env:     env,
	}
}

// RegisterUser handles user registration requests.
// @Summary Register a new user
// @Description Register a new user with username, password, and email
// @Tags user
// @Accept json
// @Produce json
// @Param user body dto.RegisterUserReq true "User registration details"
// @Success 201 {object} dto.APIResponse "User registered successfully"
// @Failure 400 {object} dto.APIResponse "Invalid request parameters"
// @Failure 409 {object} dto.APIResponse "User already exists"
// @Failure 500 {object} dto.APIResponse "Failed to register user"
// @Router /users/register [post]
func (user *UserHandler) RegisterUser(c *gin.Context) {
	var userReq dto.RegisterUserReq
	if err := c.ShouldBindJSON(&userReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}

	err := user.Service.Register(userReq.ToEntity())
	if err != nil {
		if errors.Is(err, service.ErrPasswordTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrUserAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}
		log.Printf("RegisterUser: failed to register user %q: %v", userReq.Username, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

// LoginUser handles user login requests.
// @Summary Login a user
// @Description Login a user with username and Password
// @Tags user
// @Accept json
// @Produce json
// @Param user body dto.LoginUserReq true "User login details"
// @Success 200 {object} dto.APIResponse "User logged in successfully"
// @Failure 400 {object} dto.APIResponse "Invalid request parameters"
// @Failure 401 {object} dto.APIResponse "Invalid username or password"
// @Failure 500 {object} dto.APIResponse "Failed to login user"
// @Router /users/login [post]
func (user *UserHandler) LoginUser(c *gin.Context) {
	var loginReq dto.LoginUserReq
	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}

	userEntity, err := user.Service.Login(loginReq.Username, loginReq.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) || errors.Is(err, service.ErrInvalidPassword) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
			return
		}
		log.Printf("LoginUser: unexpected login error for %q: %v", loginReq.Username, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to login user"})
		return
	}

	session := sessions.Default(c)
	prevUserID, hasPrevUser := session.Get("userID").(int)
	prevIsGuest, _ := session.Get("isGuest").(bool)
	if hasPrevUser && prevIsGuest && prevUserID > 0 && prevUserID != userEntity.ID {
		if err := user.Service.MergeGuestToUser(prevUserID, userEntity.ID); err != nil {
			log.Printf("LoginUser: failed to merge guest %d into user %d: %v", prevUserID, userEntity.ID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to bind guest session"})
			return
		}
	}

	session.Set("userID", userEntity.ID)
	session.Set("isGuest", false)
	if err := session.Save(); err != nil {
		log.Printf("LoginUser: failed to save session for user %d: %v", userEntity.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User logged in successfully", "user": dto.ToLoginUserRes(userEntity)})
}

// CurrentUser returns the user associated with the current Cookie Session.
// @Summary Get current session user
// @Description Return the current authenticated or guest user from Cookie Session
// @Tags user
// @Produce json
// @Success 200 {object} dto.LoginUserRes "Current user"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /users/me [get]
func (user *UserHandler) CurrentUser(c *gin.Context) {
	userID, ok := sessions.Default(c).Get("userID").(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	currentUser, err := user.Service.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	c.JSON(http.StatusOK, dto.ToLoginUserRes(currentUser))
}

// LogoutUser handles user logout requests.
// @Summary Logout a user
// @Description Logout a user by clearing their session
// @Tags user
// @Accept json
// @Produce json
// @Success 200 {object} dto.APIResponse "User logged out successfully"
// @Failure 400 {object} dto.APIResponse "User not found"
// @Failure 500 {object} dto.APIResponse "Failed to logout user"
// @Router /users/logout [post]
func (user *UserHandler) LogoutUser(c *gin.Context) {
	session := sessions.Default(c)
	userID := session.Get("userID")
	if userID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User not found"})
		return
	}

	session.Clear()
	session.Options(shared.BuildSessionOptions(user.env, -1))
	if err := session.Save(); err != nil {
		log.Printf("LogoutUser: failed to save session: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User logged out successfully"})
}

// CreateGuest initializes or returns the current guest session.
// @Summary Create or resume guest session
// @Description Create a guest user and store Cookie Session for guest checkout
// @Tags user
// @Produce json
// @Success 200 {object} map[string]interface{} "Session active"
// @Success 201 {object} map[string]interface{} "Guest session created"
// @Failure 500 {object} map[string]string "Failed to create guest session"
// @Router /users/guest [post]
func (user *UserHandler) CreateGuest(c *gin.Context) {
	session := sessions.Default(c)
	if existingID, ok := session.Get("userID").(int); ok && existingID > 0 {
		if existingUser, err := user.Service.GetByID(existingID); err == nil && existingUser != nil {
			c.JSON(http.StatusOK, gin.H{"message": "Session active", "user": dto.ToLoginUserRes(existingUser)})
			return
		}
	}

	guest, err := user.Service.CreateGuest()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create guest session"})
		return
	}

	session.Set("userID", guest.ID)
	session.Set("isGuest", true)
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save guest session"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Guest session created", "user": dto.ToLoginUserRes(guest)})
}

// UpgradeGuest converts the current guest account into a registered user account.
// @Summary Upgrade guest account
// @Description Bind username, email, and password to the current guest session
// @Tags user
// @Accept json
// @Produce json
// @Param request body dto.UpgradeGuestReq true "Upgrade guest details"
// @Success 200 {object} map[string]interface{} "Account upgraded successfully"
// @Failure 400 {object} map[string]string "Invalid request parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 409 {object} map[string]string "User already exists"
// @Router /users/guest/upgrade [post]
func (user *UserHandler) UpgradeGuest(c *gin.Context) {
	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID, ok := userIDValue.(int)
	if !ok || userID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	var req dto.UpgradeGuestReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}

	upgraded, err := user.Service.UpgradeGuest(userID, req.Username, req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrNotGuestAccount), errors.Is(err, service.ErrPasswordTooLong):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upgrade guest account"})
		}
		return
	}

	session := sessions.Default(c)
	session.Set("userID", upgraded.ID)
	session.Set("isGuest", false)
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Account upgraded successfully", "user": dto.ToLoginUserRes(upgraded)})
}

// ResetPassword handles user password reset requests.
// @Summary Reset user Password
// @Description Reset user password with username and new Password
// @Tags user
// @Accept json
// @Produce json
// @Param user body dto.ResetPasswordReq true "User password reset details"
// @Success 200 {object} dto.APIResponse "Password reset successfully"
// @Failure 400 {object} dto.APIResponse "Invalid request parameters"
// @Failure 500 {object} dto.APIResponse "Failed to reset password"
// @Router /user/reset_password [post]
func (user *UserHandler) ResetPassword(c *gin.Context) {
	userIDValue, ok := c.Get("userID")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID, ok := userIDValue.(int)
	if !ok || userID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	var resetReq dto.ResetPasswordReq
	if err := c.ShouldBindJSON(&resetReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}

	currentUser, err := user.Service.GetByID(userID)
	if err != nil || currentUser == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	if currentUser.Username != resetReq.Username {
		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
		return
	}

	if _, err := user.Service.Login(currentUser.Username, resetReq.OldPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid old password"})
		return
	}

	err = user.Service.ResetPassword(currentUser.Username, resetReq.NewPassword)
	if err != nil {
		if errors.Is(err, service.ErrPasswordTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reset password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}
