package model

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

// OrderItem 订单项完整冻结下单快照，不删除
type OrderItem struct {
	ID                   uint                    `gorm:"primaryKey"`
	OrderID              uint                    `gorm:"not null;index:idx_order_items_order"`
	ProductID            uint                    `gorm:"not null"`
	VariantID            uint                    `gorm:"not null"`
	ItemCode             string                  `gorm:"type:varchar(16);not null"`
	ProductName          string                  `gorm:"type:varchar(120);not null"`
	VariantName          string                  `gorm:"type:varchar(80);not null"`
	TranslationsSnapshot TranslationsMap         `gorm:"type:json"`
	SelectedModifiers    []OrderModifierSnapshot `gorm:"type:json;serializer:json;not null"`
	SpecialInstructions  string                  `gorm:"type:varchar(255);not null;default:''"`
	StockDeductedQty     int                     `gorm:"not null;default:0;check:chk_order_items_stock_deducted,stock_deducted_qty >= 0"`
	BasePriceCents       int64                   `gorm:"not null;check:chk_order_items_base_price,base_price_cents >= 0"`
	ModifiersPriceCents  int64                   `gorm:"not null;default:0;check:chk_order_items_mod_price,modifiers_price_cents >= 0"`
	UnitPriceCents       int64                   `gorm:"not null"`
	Quantity             int                     `gorm:"not null;check:chk_order_items_qty,quantity > 0"`
	SubtotalCents        int64                   `gorm:"not null"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (m OrderItem) ToEntity() e.OrderItem {
	mods := make([]e.OrderModifierSnapshot, len(m.SelectedModifiers))
	copy(mods, m.SelectedModifiers)
	return e.OrderItem{
		ID:                   int(m.ID),
		OrderID:              int(m.OrderID),
		ProductID:            int(m.ProductID),
		VariantID:            int(m.VariantID),
		ItemCode:             m.ItemCode,
		ProductName:          m.ProductName,
		VariantName:          m.VariantName,
		TranslationsSnapshot: toEntityTranslations(m.TranslationsSnapshot),
		SelectedModifiers:    mods,
		SpecialInstructions:  m.SpecialInstructions,
		StockDeductedQty:     m.StockDeductedQty,
		BasePriceCents:       m.BasePriceCents,
		ModifiersPriceCents:  m.ModifiersPriceCents,
		UnitPriceCents:       m.UnitPriceCents,
		Quantity:             m.Quantity,
		SubtotalCents:        m.SubtotalCents,
	}
}

func FromEntityOrderItem(entity e.OrderItem) OrderItem {
	mods := entity.SelectedModifiers
	if mods == nil {
		mods = []OrderModifierSnapshot{}
	}
	return OrderItem{
		OrderID:              uint(entity.OrderID),
		ProductID:            uint(entity.ProductID),
		VariantID:            uint(entity.VariantID),
		ItemCode:             entity.ItemCode,
		ProductName:          entity.ProductName,
		VariantName:          entity.VariantName,
		TranslationsSnapshot: fromEntityTranslations(entity.TranslationsSnapshot),
		SelectedModifiers:    mods,
		SpecialInstructions:  entity.SpecialInstructions,
		StockDeductedQty:     entity.StockDeductedQty,
		BasePriceCents:       entity.BasePriceCents,
		ModifiersPriceCents:  entity.ModifiersPriceCents,
		UnitPriceCents:       entity.UnitPriceCents,
		Quantity:             entity.Quantity,
		SubtotalCents:        entity.SubtotalCents,
	}
}
