package model

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type ModifierGroup struct {
	ID           uint             `gorm:"primaryKey"`
	Code         string           `gorm:"type:varchar(64);not null;uniqueIndex"`
	Title        string           `gorm:"type:varchar(80);not null"`
	Translations TranslationsMap  `gorm:"type:json"`
	MinSelect    int              `gorm:"not null;default:0;check:chk_modifier_groups_min,min_select >= 0"`
	MaxSelect    int              `gorm:"not null;default:1;check:chk_modifier_groups_max,max_select >= 1 AND max_select >= min_select"`
	Options      []ModifierOption `gorm:"foreignKey:GroupID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// SelectionType 由 Min/MaxSelect 推导，不落库
func (g ModifierGroup) SelectionType() string {
	switch {
	case g.MaxSelect > 1:
		return "MULTI"
	case g.MinSelect >= 1:
		return "SINGLE_REQUIRED"
	default:
		return "SINGLE_OPTIONAL"
	}
}

func (g ModifierGroup) ToEntity() e.ModifierGroup {
	opts := make([]e.ModifierOption, 0, len(g.Options))
	for _, opt := range g.Options {
		opts = append(opts, opt.ToEntity())
	}
	return e.ModifierGroup{
		ID:           int(g.ID),
		Code:         g.Code,
		Title:        g.Title,
		Translations: toEntityTranslations(g.Translations),
		MinSelect:    g.MinSelect,
		MaxSelect:    g.MaxSelect,
		Options:      opts,
	}
}

type ModifierOption struct {
	ID              uint            `gorm:"primaryKey"`
	GroupID         uint            `gorm:"not null;index:idx_modifier_options_group,priority:1"`
	Code            string          `gorm:"type:varchar(64);not null;uniqueIndex"`
	Name            string          `gorm:"type:varchar(80);not null"`
	Translations    TranslationsMap `gorm:"type:json"`
	ExtraPriceCents int64           `gorm:"not null;default:0;check:chk_modifier_options_price,extra_price_cents >= 0"`
	IsAvailable     bool            `gorm:"not null;default:true"`
	SortOrder       int             `gorm:"not null;default:0;index:idx_modifier_options_group,priority:2"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (o ModifierOption) ToEntity() e.ModifierOption {
	return e.ModifierOption{
		ID:              int(o.ID),
		GroupID:         int(o.GroupID),
		Code:            o.Code,
		Name:            o.Name,
		Translations:    toEntityTranslations(o.Translations),
		ExtraPriceCents: o.ExtraPriceCents,
		IsAvailable:     o.IsAvailable,
		SortOrder:       o.SortOrder,
	}
}

// VariantModifierGroup 规格级修饰组绑定（显式建模以承载 sort_order）
type VariantModifierGroup struct {
	VariantID       uint `gorm:"primaryKey"`
	ModifierGroupID uint `gorm:"primaryKey"`
	SortOrder       int  `gorm:"not null;default:0"`
}
