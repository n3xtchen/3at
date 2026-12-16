package service

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type memoryUserRepo struct {
	nextID             int
	users              map[int]*e.User
	findByCalls        int
	checkPasswordCalls int
	createErr          error
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{
		nextID: 1,
		users:  make(map[int]*e.User),
	}
}

func (r *memoryUserRepo) Create(user *e.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	for _, u := range r.users {
		if u.Username == user.Username || (user.Email != "" && u.Email == user.Email) {
			return gorm.ErrDuplicatedKey
		}
	}
	cp := *user
	cp.ID = r.nextID
	r.nextID++
	r.users[cp.ID] = &cp
	user.ID = cp.ID
	return nil
}

func (r *memoryUserRepo) Update(user *e.User, newInfo map[string]interface{}) error {
	return nil
}

func (r *memoryUserRepo) ResetPassword(user *e.User, newPassword string) error {
	existing, ok := r.users[user.ID]
	if !ok {
		return gorm.ErrRecordNotFound
	}
	existing.Password = newPassword
	user.Password = newPassword
	return nil
}

func (r *memoryUserRepo) FindBy(usernameOrEmail string) (*e.User, error) {
	r.findByCalls++
	for _, u := range r.users {
		if u.Username == usernameOrEmail || u.Email == usernameOrEmail {
			cp := *u
			return &cp, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (r *memoryUserRepo) FindByID(id int) (*e.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *memoryUserRepo) CheckPassword(user *e.User, password string) (bool, error) {
	r.checkPasswordCalls++
	return false, errors.New("CheckPassword should not be called by UserService.Login")
}

func (r *memoryUserRepo) UpgradeGuest(guestID int, username, email, password string) (*e.User, error) {
	u, ok := r.users[guestID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	u.Username = username
	u.Email = email
	u.Password = password
	u.IsGuest = false
	cp := *u
	return &cp, nil
}

func (r *memoryUserRepo) MergeGuestToUser(guestID, targetUserID int) error {
	return nil
}

func TestUserService_RegisterAndLoginWithBcrypt(t *testing.T) {
	repo := newMemoryUserRepo()
	svc := NewUserService(repo)

	plainPassword := "S3cur3P@ssword!"
	user := &e.User{
		Username: "alice",
		Email:    "alice@example.com",
		Password: plainPassword,
	}

	if err := svc.Register(user); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if user.ID == 0 {
		t.Fatalf("expected registered user to have non-zero ID")
	}
	// Register should check username and email before Create, with no redundant post-Create FindBy.
	if repo.findByCalls != 2 {
		t.Fatalf("expected 2 FindBy calls (username + email), got %d", repo.findByCalls)
	}

	stored, err := repo.FindByID(user.ID)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if stored.Password == plainPassword || !strings.HasPrefix(stored.Password, "$2") {
		t.Fatalf("expected bcrypt hash to be stored, got %q", stored.Password)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte(plainPassword)); err != nil {
		t.Fatalf("stored hash does not match plaintext password: %v", err)
	}

	// Valid login succeeds without invoking DAO.CheckPassword.
	loggedIn, err := svc.Login("alice", plainPassword)
	if err != nil {
		t.Fatalf("Login with valid password failed: %v", err)
	}
	if loggedIn.ID != user.ID {
		t.Fatalf("expected user ID %d, got %d", user.ID, loggedIn.ID)
	}
	if repo.checkPasswordCalls != 0 {
		t.Fatalf("expected Login not to call DAO.CheckPassword, got %d calls", repo.checkPasswordCalls)
	}

	// Wrong password returns ErrInvalidPassword.
	if _, err := svc.Login("alice", "wrong-password"); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}

	// Non-existent user returns ErrUserNotFound.
	if _, err := svc.Login("nobody", plainPassword); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserService_RegisterDuplicateReturnsErrUserAlreadyExists(t *testing.T) {
	repo := newMemoryUserRepo()
	svc := NewUserService(repo)

	if err := svc.Register(&e.User{
		Username: "bob",
		Email:    "bob@example.com",
		Password: "password123",
	}); err != nil {
		t.Fatalf("initial Register failed: %v", err)
	}

	// Duplicate username
	err := svc.Register(&e.User{
		Username: "bob",
		Email:    "bob2@example.com",
		Password: "password123",
	})
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists for duplicate username, got %v", err)
	}

	// Duplicate email
	err = svc.Register(&e.User{
		Username: "bob2",
		Email:    "bob@example.com",
		Password: "password123",
	})
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists for duplicate email, got %v", err)
	}

	// Concurrent DB unique constraint violation
	repo.createErr = errors.New("Error 1062 (23000): Duplicate entry 'race' for key 'users.username'")
	err = svc.Register(&e.User{
		Username: "race",
		Email:    "race@example.com",
		Password: "password123",
	})
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists on DB duplicate key error, got %v", err)
	}
}

func TestUserService_CreateGuestAndUpgradeGuestCanLogin(t *testing.T) {
	repo := newMemoryUserRepo()
	svc := NewUserService(repo)

	guest, err := svc.CreateGuest()
	if err != nil {
		t.Fatalf("CreateGuest failed: %v", err)
	}
	if !strings.HasPrefix(guest.Password, "$2") {
		t.Fatalf("expected guest password to be bcrypt-hashed, got %q", guest.Password)
	}

	newPassword := "UpgradedP@ss1"
	upgraded, err := svc.UpgradeGuest(guest.ID, "charlie", "charlie@example.com", newPassword)
	if err != nil {
		t.Fatalf("UpgradeGuest failed: %v", err)
	}
	if upgraded.IsGuest {
		t.Fatalf("expected upgraded user IsGuest=false")
	}
	if !strings.HasPrefix(upgraded.Password, "$2") {
		t.Fatalf("expected upgraded password to be bcrypt-hashed, got %q", upgraded.Password)
	}

	// Upgraded user can log in with the new credentials.
	loggedIn, err := svc.Login("charlie", newPassword)
	if err != nil {
		t.Fatalf("Login after UpgradeGuest failed: %v", err)
	}
	if loggedIn.ID != guest.ID {
		t.Fatalf("expected ID %d, got %d", guest.ID, loggedIn.ID)
	}

	// Wrong password fails.
	if _, err := svc.Login("charlie", "wrong"); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}
}

func TestUserService_ResetPasswordAndLogin(t *testing.T) {
	repo := newMemoryUserRepo()
	svc := NewUserService(repo)

	if err := svc.Register(&e.User{
		Username: "dave",
		Email:    "dave@example.com",
		Password: "OldPassword1!",
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	newPassword := "NewPassword2@"
	if err := svc.ResetPassword("dave", newPassword); err != nil {
		t.Fatalf("ResetPassword failed: %v", err)
	}

	// Old password no longer works.
	if _, err := svc.Login("dave", "OldPassword1!"); !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf("expected old password to fail with ErrInvalidPassword, got %v", err)
	}

	// New password works.
	loggedIn, err := svc.Login("dave", newPassword)
	if err != nil {
		t.Fatalf("Login with new password failed: %v", err)
	}
	if loggedIn.Username != "dave" {
		t.Fatalf("expected username 'dave', got %q", loggedIn.Username)
	}
}

func TestUserService_PasswordTooLongReturnsErrPasswordTooLong(t *testing.T) {
	repo := newMemoryUserRepo()
	svc := NewUserService(repo)
	tooLong := strings.Repeat("a", 73)

	// Register
	if err := svc.Register(&e.User{
		Username: "longpw",
		Email:    "longpw@example.com",
		Password: tooLong,
	}); !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("expected Register to return ErrPasswordTooLong, got %v", err)
	}

	// UpgradeGuest
	guest, err := svc.CreateGuest()
	if err != nil {
		t.Fatalf("CreateGuest failed: %v", err)
	}
	if _, err := svc.UpgradeGuest(guest.ID, "longguest", "longguest@example.com", tooLong); !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("expected UpgradeGuest to return ErrPasswordTooLong, got %v", err)
	}

	// ResetPassword
	if err := svc.Register(&e.User{
		Username: "normalpw",
		Email:    "normalpw@example.com",
		Password: "NormalPassword1!",
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if err := svc.ResetPassword("normalpw", tooLong); !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("expected ResetPassword to return ErrPasswordTooLong, got %v", err)
	}
}
