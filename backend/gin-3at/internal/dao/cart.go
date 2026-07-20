package dao

import (
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

type CartDao struct {
	db *gorm.DB
}

func NewCartDao(db *gorm.DB) repo.CartRepository {
	return &CartDao{db: db}
}

func (dao *CartDao) ListByUserID(userID int) ([]*e.CartItem, error) {
	var items []m.CartItem
	if err := dao.db.Where("user_id = ?", userID).
		Preload("Product.Category").
		Order("id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	result := make([]*e.CartItem, 0, len(items))
	for _, item := range items {
		entity := item.ToEntity()
		result = append(result, &entity)
	}
	return result, nil
}

func (dao *CartDao) FindByIDAndUserID(itemID, userID int) (*e.CartItem, error) {
	var item m.CartItem
	if err := dao.db.Where("id = ? AND user_id = ?", itemID, userID).
		Preload("Product.Category").
		First(&item).Error; err != nil {
		return nil, err
	}
	entity := item.ToEntity()
	return &entity, nil
}

func (dao *CartDao) FindByUserIDAndProductID(userID, productID int) (*e.CartItem, error) {
	var item m.CartItem
	if err := dao.db.Where("user_id = ? AND product_id = ?", userID, productID).
		Preload("Product.Category").
		First(&item).Error; err != nil {
		return nil, err
	}
	entity := item.ToEntity()
	return &entity, nil
}

func (dao *CartDao) Save(item *e.CartItem) error {
	itemModel := m.FromEntityCartItem(item)
	if err := dao.db.Create(itemModel).Error; err != nil {
		return err
	}
	item.ID = int(itemModel.ID)
	return nil
}

func (dao *CartDao) UpdateQuantity(itemID, userID, quantity int) error {
	result := dao.db.Model(&m.CartItem{}).
		Where("id = ? AND user_id = ?", itemID, userID).
		Update("quantity", quantity)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (dao *CartDao) Delete(itemID, userID int) error {
	result := dao.db.Unscoped().Where("id = ? AND user_id = ?", itemID, userID).Delete(&m.CartItem{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
