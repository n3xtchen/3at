package model

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type Category struct {
	ID           uint            `gorm:"primaryKey"`
	Slug         string          `gorm:"type:varchar(64);not null;uniqueIndex"`
	Name         string          `gorm:"type:varchar(80);not null"`
	Description  string          `gorm:"type:varchar(255);not null;default:''"`
	Translations TranslationsMap `gorm:"type:json"`
	SectionGroup string          `gorm:"type:varchar(32);not null;default:''"`
	SortOrder    int             `gorm:"not null;default:0;index:idx_categories_sort,priority:2"`
	IsActive     bool            `gorm:"not null;default:true;index:idx_categories_sort,priority:1"`
	Products     []Product       `gorm:"foreignKey:CategoryID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (m Category) ToEntity() e.Category {
	return e.Category{
		ID:           int(m.ID),
		Slug:         m.Slug,
		Name:         m.Name,
		Description:  m.Description,
		Translations: toEntityTranslations(m.Translations),
		SectionGroup: m.SectionGroup,
		SortOrder:    m.SortOrder,
		IsActive:     m.IsActive,
	}
}

func FromEntityCategory(entity *e.Category) *Category {
	return &Category{
		ID:           uint(entity.ID),
		Slug:         entity.Slug,
		Name:         entity.Name,
		Description:  entity.Description,
		Translations: fromEntityTranslations(entity.Translations),
		SectionGroup: entity.SectionGroup,
		SortOrder:    entity.SortOrder,
		IsActive:     entity.IsActive,
	}
}
