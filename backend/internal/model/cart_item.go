package model

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

// CartItem 购物车行硬删除
type CartItem struct {
	ID                  uint                    `gorm:"primaryKey"`
	UserID              uint                    `gorm:"not null;uniqueIndex:uk_cart_user_variant_opts,priority:1"`
	VariantID           uint                    `gorm:"not null;uniqueIndex:uk_cart_user_variant_opts,priority:2"`
	Variant             ProductVariant          `gorm:"foreignKey:VariantID"`
	OptionsHash         string                  `gorm:"type:char(64);not null;uniqueIndex:uk_cart_user_variant_opts,priority:3"`
	SelectedModifiers   []CartModifierSelection `gorm:"type:json;serializer:json;not null"`
	SpecialInstructions string                  `gorm:"type:varchar(255);not null;default:''"`
	Quantity            int                     `gorm:"not null;default:1;check:chk_cart_quantity,quantity > 0"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (item CartItem) ToEntity() e.CartItem {
	mods := make([]e.CartModifierSelection, len(item.SelectedModifiers))
	copy(mods, item.SelectedModifiers)
	return e.CartItem{
		ID:                  int(item.ID),
		UserID:              int(item.UserID),
		VariantID:           int(item.VariantID),
		Variant:             item.Variant.ToEntityWithProduct(),
		OptionsHash:         item.OptionsHash,
		SelectedModifiers:   mods,
		SpecialInstructions: item.SpecialInstructions,
		Quantity:            item.Quantity,
	}
}

func FromEntityCartItem(item *e.CartItem) *CartItem {
	mods := item.SelectedModifiers
	if mods == nil {
		mods = []CartModifierSelection{}
	}
	return &CartItem{
		ID:                  uint(item.ID),
		UserID:              uint(item.UserID),
		VariantID:           uint(item.VariantID),
		OptionsHash:         item.OptionsHash,
		SelectedModifiers:   mods,
		SpecialInstructions: item.SpecialInstructions,
		Quantity:            item.Quantity,
	}
}
