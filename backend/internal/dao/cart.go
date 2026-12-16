package dao

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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
		Preload("Variant").
		Preload("Variant.Product").
		Preload("Variant.Product.Category").
		Order("id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	return dao.hydrateCartItems(items)
}

func (dao *CartDao) FindByIDAndUserID(itemID, userID int) (*e.CartItem, error) {
	var item m.CartItem
	if err := dao.db.Where("id = ? AND user_id = ?", itemID, userID).
		Preload("Variant").
		Preload("Variant.Product").
		Preload("Variant.Product.Category").
		First(&item).Error; err != nil {
		return nil, err
	}
	hydrated, err := dao.hydrateCartItems([]m.CartItem{item})
	if err != nil {
		return nil, err
	}
	return hydrated[0], nil
}

func (dao *CartDao) FindByUserVariantHash(userID, variantID int, optionsHash string) (*e.CartItem, error) {
	var item m.CartItem
	if err := dao.db.Where("user_id = ? AND variant_id = ? AND options_hash = ?", userID, variantID, optionsHash).
		Preload("Variant").
		Preload("Variant.Product").
		Preload("Variant.Product.Category").
		First(&item).Error; err != nil {
		return nil, err
	}
	hydrated, err := dao.hydrateCartItems([]m.CartItem{item})
	if err != nil {
		return nil, err
	}
	return hydrated[0], nil
}

func (dao *CartDao) Upsert(item *e.CartItem) error {
	itemModel := m.FromEntityCartItem(item)
	if err := dao.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "variant_id"}, {Name: "options_hash"}},
		DoUpdates: clause.Assignments(map[string]any{
			"quantity":   gorm.Expr("quantity + VALUES(quantity)"),
			"updated_at": gorm.Expr("CURRENT_TIMESTAMP(3)"),
		}),
	}).Create(itemModel).Error; err != nil {
		return err
	}

	// 回读最新行以同步 ID 和累加后的 Quantity
	var saved m.CartItem
	if err := dao.db.Where("user_id = ? AND variant_id = ? AND options_hash = ?", item.UserID, item.VariantID, item.OptionsHash).
		First(&saved).Error; err != nil {
		return err
	}
	item.ID = int(saved.ID)
	item.Quantity = saved.Quantity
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
	result := dao.db.Where("id = ? AND user_id = ?", itemID, userID).Delete(&m.CartItem{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (dao *CartDao) ClearByUserID(userID int) error {
	return dao.db.Where("user_id = ?", userID).Delete(&m.CartItem{}).Error
}

func (dao *CartDao) hydrateCartItems(items []m.CartItem) ([]*e.CartItem, error) {
	variantIDs := make([]uint, 0, len(items))
	for _, item := range items {
		variantIDs = append(variantIDs, item.VariantID)
	}
	groupsByVariant, err := loadModifierGroupsForVariants(dao.db, variantIDs)
	if err != nil {
		return nil, err
	}

	result := make([]*e.CartItem, 0, len(items))
	for _, item := range items {
		ent := item.ToEntity()
		ent.Variant.ModifierGroups = groupsByVariant[item.VariantID]
		result = append(result, &ent)
	}
	return result, nil
}
