package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
)

var (
	// ErrUserNotFound is returned when a user is not found in the system.
	ErrUserNotFound = &BizError{Code: 10001, Message: "User not found"}
	// ErrInvalidPassword is returned when the provided password does not match.
	ErrInvalidPassword = &BizError{Code: 10002, Message: "Invalid password"}
	// ErrUserAlreadyExists is returned when trying to register a user that already exists.
	ErrUserAlreadyExists = &BizError{Code: 10003, Message: "User already exists"}
	// ErrUserRegistrationFailed is returned when user registration fails.
	ErrUserRegistrationFailed = &BizError{Code: 10004, Message: "User registration failed"}
	// ErrUserResetPasswordFailed is returned when resetting a user's password fails.
	ErrUserResetPasswordFailed = &BizError{Code: 10005, Message: "User reset password failed"}
	// ErrNotGuestAccount is returned when attempting a guest-only operation on a registered account.
	ErrNotGuestAccount = &BizError{Code: 400, Message: "Account is already registered"}
	// ErrPasswordTooLong is returned when a password exceeds bcrypt's 72-byte limit.
	ErrPasswordTooLong = &BizError{Code: http.StatusBadRequest, Message: "Password exceeds maximum length of 72 bytes"}
)

type UserService interface {

	// Register a new User
	Register(user *e.User) error

	// CreateGuest creates a shadow guest user account.
	CreateGuest() (*e.User, error)

	// UpgradeGuest converts a guest user into a registered user.
	UpgradeGuest(guestID int, username, email, password string) (*e.User, error)

	// MergeGuestToUser merges guest data into an existing registered user.
	MergeGuestToUser(guestID, targetUserID int) error

	// Reset Password
	ResetPassword(username, newPassword string) error

	// Login
	Login(username, password string) (*e.User, error)

	// GetByID retrieves a user by ID.
	GetByID(id int) (*e.User, error)

	// Logout
	Logout(userID int) error
}

type UserServiceImp struct {
	UserRepo repo.UserRepository
}

func NewUserService(userRepo repo.UserRepository) UserService {
	return &UserServiceImp{
		UserRepo: userRepo,
	}
}

func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return "", ErrPasswordTooLong
		}
		return "", err
	}
	return string(hashed), nil
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrUserAlreadyExists) || errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "Duplicate entry") || strings.Contains(msg, "UNIQUE constraint failed")
}

func (s *UserServiceImp) Register(user *e.User) error {
	// Check if username or email is already registered
	if existingUser, err := s.UserRepo.FindBy(user.Username); err == nil && existingUser != nil {
		return ErrUserAlreadyExists
	}
	if user.Email != "" {
		if existingByEmail, err := s.UserRepo.FindBy(user.Email); err == nil && existingByEmail != nil {
			return ErrUserAlreadyExists
		}
	}

	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		if errors.Is(err, ErrPasswordTooLong) {
			return ErrPasswordTooLong
		}
		return ErrUserRegistrationFailed
	}
	user.Password = hashedPassword

	if err := s.UserRepo.Create(user); err != nil {
		if isDuplicateKeyError(err) {
			return ErrUserAlreadyExists
		}
		return ErrUserRegistrationFailed
	}

	return nil
}

func (s *UserServiceImp) ResetPassword(username, newPassword string) error {
	// Check if the user exists
	existingUser, err := s.UserRepo.FindBy(username)
	if err != nil || existingUser == nil {
		return ErrUserNotFound
	}

	hashedPassword, err := hashPassword(newPassword)
	if err != nil {
		if errors.Is(err, ErrPasswordTooLong) {
			return ErrPasswordTooLong
		}
		return ErrUserResetPasswordFailed
	}

	// Reset the password
	err = s.UserRepo.ResetPassword(existingUser, hashedPassword)
	if err != nil {
		return ErrUserResetPasswordFailed
	}

	return nil
}

func (s *UserServiceImp) Login(username, password string) (*e.User, error) {
	// Check if the user exists
	existingUser, err := s.UserRepo.FindBy(username)
	if err != nil || existingUser == nil {
		return nil, ErrUserNotFound
	}

	// Verify password using bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(password)); err != nil {
		return nil, ErrInvalidPassword
	}

	return existingUser, nil
}

func (s *UserServiceImp) GetByID(id int) (*e.User, error) {
	return s.UserRepo.FindByID(id)
}

func (s *UserServiceImp) Logout(userID int) error {
	// Implement logout logic if needed, e.g., clearing session or token
	// For now, we can just return nil as there's no specific action required
	return nil
}

func (s *UserServiceImp) CreateGuest() (*e.User, error) {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(buf)
	hashedPassword, err := hashPassword("guest_" + token)
	if err != nil {
		return nil, err
	}
	guest := &e.User{
		Username: "g_" + token,
		Email:    "g_" + token + "@guest.local",
		Password: hashedPassword,
		IsGuest:  true,
	}
	if err := s.UserRepo.Create(guest); err != nil {
		return nil, err
	}
	return guest, nil
}

func (s *UserServiceImp) UpgradeGuest(guestID int, username, email, password string) (*e.User, error) {
	existing, err := s.UserRepo.FindByID(guestID)
	if err != nil || existing == nil {
		return nil, ErrUserNotFound
	}
	if !existing.IsGuest {
		return nil, ErrNotGuestAccount
	}

	if byUsername, err := s.UserRepo.FindBy(username); err == nil && byUsername != nil && byUsername.ID != guestID {
		return nil, ErrUserAlreadyExists
	}
	if byEmail, err := s.UserRepo.FindBy(email); err == nil && byEmail != nil && byEmail.ID != guestID {
		return nil, ErrUserAlreadyExists
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	upgraded, err := s.UserRepo.UpgradeGuest(guestID, username, email, hashedPassword)
	if err != nil {
		if isDuplicateKeyError(err) {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}
	return upgraded, nil
}

func (s *UserServiceImp) MergeGuestToUser(guestID, targetUserID int) error {
	return s.UserRepo.MergeGuestToUser(guestID, targetUserID)
}
