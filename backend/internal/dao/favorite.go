package dao

import (
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

type FavoriteDao struct {
	db *gorm.DB
}

func NewFavoriteDao(db *gorm.DB) repo.FavoriteRepository {
	return &FavoriteDao{db: db}
}

func (dao *FavoriteDao) ListByUserID(userID int) ([]*e.Favorite, error) {
	var favorites []m.Favorite
	if err := dao.db.Where("user_id = ?", userID).
		Preload("Product.Category").
		Preload("Product.Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Order("id ASC").
		Find(&favorites).Error; err != nil {
		return nil, err
	}

	result := make([]*e.Favorite, 0, len(favorites))
	for _, favorite := range favorites {
		entity := favorite.ToEntity()
		result = append(result, &entity)
	}
	return result, nil
}

func (dao *FavoriteDao) FindByUserIDAndProductID(userID, productID int) (*e.Favorite, error) {
	var favorite m.Favorite
	if err := dao.db.Where("user_id = ? AND product_id = ?", userID, productID).
		Preload("Product.Category").
		Preload("Product.Variants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		First(&favorite).Error; err != nil {
		return nil, err
	}
	entity := favorite.ToEntity()
	return &entity, nil
}

func (dao *FavoriteDao) Save(favorite *e.Favorite) error {
	favoriteModel := m.FromEntityFavorite(favorite)
	if err := dao.db.Create(favoriteModel).Error; err != nil {
		return err
	}
	favorite.ID = int(favoriteModel.ID)
	return nil
}

func (dao *FavoriteDao) DeleteByProductID(userID, productID int) error {
	result := dao.db.Unscoped().Where("user_id = ? AND product_id = ?", userID, productID).Delete(&m.Favorite{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
