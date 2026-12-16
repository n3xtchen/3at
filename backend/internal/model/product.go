package model

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type Product struct {
	ID           uint             `gorm:"primaryKey"`
	ItemCode     string           `gorm:"type:varchar(16);not null;uniqueIndex"`
	CategoryID   uint             `gorm:"not null;index:idx_products_category_sort,priority:1"`
	Category     Category         `gorm:"foreignKey:CategoryID"`
	Name         string           `gorm:"type:varchar(120);not null"`
	Description  string           `gorm:"type:varchar(500);not null;default:''"`
	Translations TranslationsMap  `gorm:"type:json"`
	ImageURL     string           `gorm:"type:varchar(255);not null;default:''"`
	IsFeatured   bool             `gorm:"not null;default:false"`
	Badge        string           `gorm:"type:varchar(40);not null;default:''"`
	IsUpsell     bool             `gorm:"not null;default:false"`
	IsSpicy      bool             `gorm:"not null;default:false"`
	IsAvailable  bool             `gorm:"not null;default:true;index:idx_products_category_sort,priority:2"`
	SortOrder    int              `gorm:"not null;default:0;index:idx_products_category_sort,priority:3"`
	Variants     []ProductVariant `gorm:"foreignKey:ProductID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (m Product) ToEntity() e.Product {
	variants := make([]e.ProductVariant, 0, len(m.Variants))
	for _, v := range m.Variants {
		variants = append(variants, v.ToEntity())
	}
	return e.Product{
		ID:           int(m.ID),
		ItemCode:     m.ItemCode,
		CategoryID:   int(m.CategoryID),
		Category:     m.Category.ToEntity(),
		Name:         m.Name,
		Description:  m.Description,
		Translations: toEntityTranslations(m.Translations),
		ImageURL:     m.ImageURL,
		IsFeatured:   m.IsFeatured,
		Badge:        m.Badge,
		IsUpsell:     m.IsUpsell,
		IsSpicy:      m.IsSpicy,
		IsAvailable:  m.IsAvailable,
		SortOrder:    m.SortOrder,
		Variants:     variants,
	}
}

func FromEntityProduct(entity *e.Product) *Product {
	return &Product{
		ID:           uint(entity.ID),
		ItemCode:     entity.ItemCode,
		CategoryID:   uint(entity.CategoryID),
		Name:         entity.Name,
		Description:  entity.Description,
		Translations: fromEntityTranslations(entity.Translations),
		ImageURL:     entity.ImageURL,
		IsFeatured:   entity.IsFeatured,
		Badge:        entity.Badge,
		IsUpsell:     entity.IsUpsell,
		IsSpicy:      entity.IsSpicy,
		IsAvailable:  entity.IsAvailable,
		SortOrder:    entity.SortOrder,
	}
}

type ProductVariant struct {
	ID             uint            `gorm:"primaryKey"`
	ProductID      uint            `gorm:"not null;index:idx_variants_product_sort,priority:1"`
	Product        *Product        `gorm:"foreignKey:ProductID"`
	SKUCode        string          `gorm:"type:varchar(32);not null;uniqueIndex"`
	Name           string          `gorm:"type:varchar(80);not null"`
	Description    string          `gorm:"type:varchar(255);not null;default:''"`
	Translations   TranslationsMap `gorm:"type:json"`
	PriceCents     int64           `gorm:"not null;check:chk_variants_price,price_cents >= 0"`
	Stock          *int            `gorm:"default:null;check:chk_variants_stock,stock IS NULL OR stock >= 0"`
	IsDefault      bool            `gorm:"not null;default:false"`
	IsAvailable    bool            `gorm:"not null;default:true;index:idx_variants_product_sort,priority:2"`
	ScheduleKey    *string         `gorm:"type:varchar(32);default:null"`
	SortOrder      int             `gorm:"not null;default:0;index:idx_variants_product_sort,priority:3"`
	ModifierGroups []ModifierGroup `gorm:"many2many:variant_modifier_groups;joinForeignKey:VariantID;joinReferences:ModifierGroupID"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (v ProductVariant) ToEntity() e.ProductVariant {
	groups := make([]e.ModifierGroup, 0, len(v.ModifierGroups))
	for _, g := range v.ModifierGroups {
		groups = append(groups, g.ToEntity())
	}
	var stockCopy *int
	if v.Stock != nil {
		s := *v.Stock
		stockCopy = &s
	}
	var scheduleKeyCopy *string
	if v.ScheduleKey != nil {
		k := *v.ScheduleKey
		scheduleKeyCopy = &k
	}
	return e.ProductVariant{
		ID:             int(v.ID),
		ProductID:      int(v.ProductID),
		SKUCode:        v.SKUCode,
		Name:           v.Name,
		Description:    v.Description,
		Translations:   toEntityTranslations(v.Translations),
		PriceCents:     v.PriceCents,
		Stock:          stockCopy,
		IsDefault:      v.IsDefault,
		IsAvailable:    v.IsAvailable,
		ScheduleKey:    scheduleKeyCopy,
		SortOrder:      v.SortOrder,
		ModifierGroups: groups,
	}
}

// ToEntityWithProduct 转换规格实体并附带所属商品信息（供购物车等场景使用）。
func (v ProductVariant) ToEntityWithProduct() e.ProductVariant {
	ent := v.ToEntity()
	if v.Product != nil {
		p := v.Product.ToEntity()
		ent.Product = &p
	}
	return ent
}
