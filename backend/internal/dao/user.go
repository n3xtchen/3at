package dao

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/n3xtchen/gin-3at/internal/domain/entity"
	"github.com/n3xtchen/gin-3at/internal/domain/repository"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

// UserDao implements the UserRepository interface.
type UserDao struct {
	db *gorm.DB
}

// NewUserRepository creates a new instance of UserRepositoryImp.
func NewUserDao(db *gorm.DB) repository.UserRepository {
	return &UserDao{
		db: db,
	}
}

// CreateUser creates a new user with the given details.
func (repo *UserDao) Create(user *entity.User) error {

	userModel := m.FromEntityUser(user)

	if err := repo.db.Create(userModel).Error; err != nil {
		return err
	}

	// Update the user entity with the new ID
	user.ID = userModel.ToEntity().ID
	return nil
}

// UpdateUser updates an existing user with the given details.
func (repo *UserDao) Update(user *entity.User, newInfo map[string]interface{}) error {

	userModel := m.FromEntityUser(user)

	if err := repo.db.Model(userModel).Updates(newInfo).Error; err != nil {
		return err
	}
	return nil
}

// ResetPassword resets the user's password.
func (repo *UserDao) ResetPassword(user *entity.User, newPassword string) error {
	userModel := m.FromEntityUser(user)
	userModel.Password = newPassword // Assuming newPassword is already hashed

	if err := repo.db.Model(&userModel).Update("password", userModel.Password).Error; err != nil {
		return err
	}

	// Update the user entity with the new Password
	user.Password = userModel.Password

	return nil
}

// FindBy checks if a user exists by username or email.
func (repo *UserDao) FindBy(usernameOrEmail string) (*entity.User, error) {
	var userModel m.User
	if err := repo.db.Where("username = ? OR email = ?", usernameOrEmail, usernameOrEmail).First(&userModel).Error; err != nil {
		return nil, err
	}
	user := userModel.ToEntity()
	return &user, nil
}

func (repo *UserDao) FindByID(id int) (*entity.User, error) {
	var userModel m.User
	if err := repo.db.First(&userModel, id).Error; err != nil {
		return nil, err
	}
	user := userModel.ToEntity()
	return &user, nil
}

// CheckPassword checks if the provided plaintext password matches the user's stored bcrypt hash.
func (repo *UserDao) CheckPassword(user *entity.User, password string) (bool, error) {
	var userModel m.User
	if err := repo.db.First(&userModel, user.ID).Error; err != nil {
		return false, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(userModel.Password), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// UpgradeGuest converts a guest user account into a registered user account.
func (repo *UserDao) UpgradeGuest(guestID int, username, email, password string) (*entity.User, error) {
	var upgraded entity.User
	err := repo.db.Transaction(func(tx *gorm.DB) error {
		var userModel m.User
		if err := tx.First(&userModel, guestID).Error; err != nil {
			return err
		}
		if err := tx.Model(&userModel).Updates(map[string]interface{}{
			"username": username,
			"email":    email,
			"password": password,
			"is_guest": false,
		}).Error; err != nil {
			return err
		}
		if err := tx.First(&userModel, guestID).Error; err != nil {
			return err
		}
		upgraded = userModel.ToEntity()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &upgraded, nil
}

// MergeGuestToUser transfers guest cart items, addresses, and orders to a target registered user.
func (repo *UserDao) MergeGuestToUser(guestID, targetUserID int) error {
	if guestID <= 0 || targetUserID <= 0 || guestID == targetUserID {
		return nil
	}

	return repo.db.Transaction(func(tx *gorm.DB) error {
		var guestUser m.User
		if err := tx.First(&guestUser, guestID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		if !guestUser.IsGuest {
			return nil
		}

		var guestItems []m.CartItem
		if err := tx.Where("user_id = ?", guestID).Find(&guestItems).Error; err != nil {
			return err
		}
		for _, guestItem := range guestItems {
			var variant m.ProductVariant
			hasVariant := tx.First(&variant, guestItem.VariantID).Error == nil

			var existing m.CartItem
			err := tx.Where("user_id = ? AND variant_id = ? AND options_hash = ?", targetUserID, guestItem.VariantID, guestItem.OptionsHash).First(&existing).Error
			if err == nil {
				newQty := existing.Quantity + guestItem.Quantity
				if hasVariant && variant.Stock != nil && *variant.Stock > 0 && newQty > *variant.Stock {
					newQty = *variant.Stock
				}
				if err := tx.Model(&existing).Update("quantity", newQty).Error; err != nil {
					return err
				}
				if err := tx.Delete(&guestItem).Error; err != nil {
					return err
				}
			} else if err == gorm.ErrRecordNotFound {
				updates := map[string]any{"user_id": uint(targetUserID)}
				if hasVariant && variant.Stock != nil && *variant.Stock > 0 && guestItem.Quantity > *variant.Stock {
					updates["quantity"] = *variant.Stock
				}
				if err := tx.Model(&guestItem).Updates(updates).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		if err := tx.Model(&m.Address{}).Where("user_id = ?", guestID).Update("user_id", targetUserID).Error; err != nil {
			return err
		}
		if err := tx.Model(&m.Order{}).Where("buyer_id = ?", guestID).Update("buyer_id", uint(targetUserID)).Error; err != nil {
			return err
		}
		if err := tx.Delete(&guestUser).Error; err != nil {
			return err
		}
		return nil
	})
}
