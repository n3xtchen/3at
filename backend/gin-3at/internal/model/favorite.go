package model

import (
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type Favorite struct {
	gorm.Model
	UserID    uint    `gorm:"not null;uniqueIndex:idx_favorite_user_product"`
	User      User    `gorm:"foreignKey:UserID;references:ID"`
	ProductID uint    `gorm:"not null;uniqueIndex:idx_favorite_user_product"`
	Product   Product `gorm:"foreignKey:ProductID;references:ID"`
}

func (favorite Favorite) ToEntity() e.Favorite {
	return e.Favorite{
		ID:        int(favorite.ID),
		UserID:    int(favorite.UserID),
		ProductID: int(favorite.ProductID),
		Product:   favorite.Product.ToEntity(),
	}
}

func FromEntityFavorite(favorite *e.Favorite) *Favorite {
	return &Favorite{
		Model:     gorm.Model{ID: uint(favorite.ID)},
		UserID:    uint(favorite.UserID),
		ProductID: uint(favorite.ProductID),
	}
}
