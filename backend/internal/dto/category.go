package dto

import (
	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type CategoryReq struct {
	CategoryID int `uri:"id" binding:"required"`
}

type CategoryRes struct {
	CategoryID   int               `json:"category_id"`
	Slug         string            `json:"slug"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Translations e.TranslationsMap `json:"translations,omitempty"`
	SectionGroup string            `json:"section_group,omitempty"`
	SortOrder    int               `json:"sort_order"`
	IsActive     bool              `json:"is_active"`
}

// CategroyRes 兼容旧拼写引用
type CategroyRes = CategoryRes

func ToCategoryRes(category *e.Category, lang ...string) CategoryRes {
	name := category.Name
	desc := category.Description
	if len(lang) > 0 && lang[0] != "" && category.Translations != nil {
		if t, ok := category.Translations[lang[0]]; ok {
			if t.Name != "" {
				name = t.Name
			}
			if t.Description != "" {
				desc = t.Description
			}
		}
	}
	return CategoryRes{
		CategoryID:   category.ID,
		Slug:         category.Slug,
		Name:         name,
		Description:  desc,
		Translations: category.Translations,
		SectionGroup: category.SectionGroup,
		SortOrder:    category.SortOrder,
		IsActive:     category.IsActive,
	}
}
