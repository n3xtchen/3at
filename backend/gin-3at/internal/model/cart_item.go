package model

import (
	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type CartItem struct {
	gorm.Model
	UserID    uint    `gorm:"not null;uniqueIndex:idx_cart_user_product"`
	User      User    `gorm:"foreignKey:UserID;references:ID"`
	ProductID uint    `gorm:"not null;uniqueIndex:idx_cart_user_product"`
	Product   Product `gorm:"foreignKey:ProductID;references:ID"`
	Quantity  int     `gorm:"not null"`
}

func (item CartItem) ToEntity() e.CartItem {
	return e.CartItem{
		ID:        int(item.ID),
		UserID:    int(item.UserID),
		ProductID: int(item.ProductID),
		Quantity:  item.Quantity,
		Product:   item.Product.ToEntity(),
	}
}

func FromEntityCartItem(item *e.CartItem) *CartItem {
	return &CartItem{
		Model:     gorm.Model{ID: uint(item.ID)},
		UserID:    uint(item.UserID),
		ProductID: uint(item.ProductID),
		Quantity:  item.Quantity,
	}
}
