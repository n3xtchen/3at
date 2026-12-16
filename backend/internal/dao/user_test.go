package dao

import (
	"testing"

	"golang.org/x/crypto/bcrypt"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

// Test Create User
func TestUserDaoCreateUser(t *testing.T) {
	dao := NewUserDao(db)

	// Create a new user
	user := &e.User{
		Username: "testuser",
		Password: "testpassword",
		Email:    "testUser@email.com",
	}
	err := dao.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Verify the user was created
	var createdUser m.User

	err = db.Where("username = ?", user.Username).First(&createdUser).Error
	if err != nil {
		t.Fatalf("Failed to find created user: %v", err)
	}
	if createdUser.Username != user.Username || createdUser.Email != user.Email {
		t.Fatalf("Created user does not match expected values: got %v, want %v", createdUser, user)
	}
	// Log success
	t.Logf("User %s created successfully with ID %d", user.Username, createdUser.ID)
}

// Test Find User By Username or Email
func TestUserDaoFindBy(t *testing.T) {
	dao := NewUserDao(db)

	// Create a new user
	user := &e.User{
		Username: "finduser",
		Password: "findpassword",
		Email:    "finduser@mail.com",
	}

	err := dao.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user for find test: %v", err)
	}
	// Find the user by Username
	foundUser, err := dao.FindBy(user.Username)
	if err != nil {
		t.Fatalf("Failed to find user by username: %v", err)
	}
	if foundUser.Username != user.Username || foundUser.Email != user.Email {
		t.Fatalf("Found user does not match expected values: got %v, want %v", foundUser, user)
	}
	// Find the user by Email
	foundUserByEmail, err := dao.FindBy(user.Email)
	if err != nil {
		t.Fatalf("Failed to find user by email: %v", err)
	}
	if foundUserByEmail.Username != user.Username || foundUserByEmail.Email != user.Email {
		t.Fatalf("Found user by email does not match expected values: got %v, want %v", foundUserByEmail, user)
	}
	// Log successfully
	t.Logf("User %s found successfully with ID %d", user.Username, foundUser.ID)
}

// Test Check Password
func TestUserDaoCheckPassword(t *testing.T) {
	dao := NewUserDao(db)

	plainPassword := "checkpassword"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	// Create a new user with bcrypt-hashed password
	user := &e.User{
		Username: "checkuser",
		Password: string(hashedPassword),
		Email:    "checkuser@mail.com",
	}

	err = dao.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user for password check test: %v", err)
	}
	// Check the Password
	isValid, err := dao.CheckPassword(user, plainPassword)
	if err != nil {
		t.Fatalf("Failed to check password: %v", err)
	}
	if !isValid {
		t.Fatalf("Password check failed for user %s", user.Username)
	}
	// Wrong password should return false, nil
	isValid, err = dao.CheckPassword(user, "wrongpassword")
	if err != nil {
		t.Fatalf("Unexpected error for wrong password: %v", err)
	}
	if isValid {
		t.Fatalf("Expected wrong password to fail verification")
	}
	// Log successfully
	t.Logf("Password for user %s is valid", user.Username)
}

// Test Reset Password
func TestUserDaoResetPassword(t *testing.T) {
	dao := NewUserDao(db)

	oldHashed, err := bcrypt.GenerateFromPassword([]byte("oldpassword"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash old password: %v", err)
	}

	// Create a new user
	user := &e.User{
		Username: "resetuser",
		Password: string(oldHashed),
		Email:    "resetuser@mail.com",
	}

	err = dao.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user for password reset test: %v", err)
	}
	// Reset the Password
	newPassword := "newpassword"
	newHashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash new password: %v", err)
	}

	err = dao.ResetPassword(user, string(newHashed))
	if err != nil {
		t.Fatalf("Failed to reset password: %v", err)
	}

	// Verify the Password was Reset
	isValid, err := dao.CheckPassword(user, newPassword)
	if err != nil {
		t.Fatalf("Failed to check password after reset: %v", err)
	}

	if !isValid {
		t.Fatalf("Password reset failed for user %s", user.Username)
	}

	// Log successfully
	t.Logf("Password for user %s reset successfully", user.Username)
}

// Test Update User Or Error
func TestUserDaoUpdateUser(t *testing.T) {
	dao := NewUserDao(db)

	// Create a new user
	user := &e.User{
		Username: "updateuser",
		Password: "updatepassword",
		Email:    "updateuser@mail.com",
	}

	err := dao.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user for update test: %v", err)
	}

	// Update the User
	newInfo := map[string]interface{}{
		"Email": "new updateuser@mail.com",
	}

	err = dao.Update(user, newInfo)
	if err != nil {
		t.Fatalf("Failed to update user: %v", err)
	}
	// Verify the User was Updated
	var updatedUser m.User
	err = db.Where("username = ?", user.Username).First(&updatedUser).Error
	if err != nil {
		t.Fatalf("Failed to find updated user: %v", err)
	}
	if updatedUser.Email != newInfo["Email"] {
		t.Fatalf("Updated user does not match expected values: got %v, want %v", updatedUser.Email, newInfo["Email"])
	}
	// Log successfully
	t.Logf("User %s updated successfully with new email %s", user.Username, updatedUser.Email)

}

func TestUserDaoMergeGuestToUserWithOptionsHashAndStockCap(t *testing.T) {
	userDao := NewUserDao(db)

	guest := &e.User{
		Username: "guest_merge_1",
		Password: "pw",
		Email:    "guest_merge_1@example.com",
		IsGuest:  true,
	}
	target := &e.User{
		Username: "target_merge_1",
		Password: "pw",
		Email:    "target_merge_1@example.com",
		IsGuest:  false,
	}
	if err := userDao.Create(guest); err != nil {
		t.Fatalf("create guest: %v", err)
	}
	if err := userDao.Create(target); err != nil {
		t.Fatalf("create target: %v", err)
	}

	hashSame := "1111111111111111111111111111111111111111111111111111111111111111"
	hashDiff := "2222222222222222222222222222222222222222222222222222222222222222"

	// Variant 2 (Pork Dumplings) 有 stock=10 限量；目标已有 7，访客有 6 -> 合并后封顶为 10
	// Variant 1 (Egg Roll) stock=NULL 不限库存；目标已有 8，访客有 9 -> 合并后为 17 不封顶
	// Variant 2 不同 hash -> 直接改写 user_id 保留为独立行
	seedRows := []m.CartItem{
		{UserID: uint(target.ID), VariantID: 2, OptionsHash: hashSame, SelectedModifiers: []m.CartModifierSelection{}, Quantity: 7},
		{UserID: uint(guest.ID), VariantID: 2, OptionsHash: hashSame, SelectedModifiers: []m.CartModifierSelection{}, Quantity: 6},
		{UserID: uint(guest.ID), VariantID: 2, OptionsHash: hashDiff, SelectedModifiers: []m.CartModifierSelection{}, Quantity: 2},
		{UserID: uint(target.ID), VariantID: 1, OptionsHash: hashSame, SelectedModifiers: []m.CartModifierSelection{}, Quantity: 8},
		{UserID: uint(guest.ID), VariantID: 1, OptionsHash: hashSame, SelectedModifiers: []m.CartModifierSelection{}, Quantity: 9},
	}
	for _, row := range seedRows {
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("seed cart row: %v", err)
		}
	}

	if err := userDao.MergeGuestToUser(guest.ID, target.ID); err != nil {
		t.Fatalf("MergeGuestToUser failed: %v", err)
	}

	var merged []m.CartItem
	if err := db.Where("user_id = ?", target.ID).Order("variant_id ASC, options_hash ASC").Find(&merged).Error; err != nil {
		t.Fatalf("query merged cart: %v", err)
	}
	if len(merged) != 3 {
		t.Fatalf("expected 3 merged rows, got %d: %+v", len(merged), merged)
	}
	if merged[0].VariantID != 1 || merged[0].Quantity != 17 {
		t.Fatalf("unlimited stock variant should not be capped, got %+v", merged[0])
	}
	if merged[1].VariantID != 2 || merged[1].OptionsHash != hashSame || merged[1].Quantity != 10 {
		t.Fatalf("limited stock variant should be capped at 10, got %+v", merged[1])
	}
	if merged[2].VariantID != 2 || merged[2].OptionsHash != hashDiff || merged[2].Quantity != 2 {
		t.Fatalf("distinct options_hash row should transfer intact, got %+v", merged[2])
	}
}
