package dto

import (
	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type ProductReq struct {
	ProductID int `uri:"id" binding:"required"`
}

type ModifierOptionRes struct {
	ID              int               `json:"id"`
	Code            string            `json:"code"`
	Name            string            `json:"name"`
	Translations    e.TranslationsMap `json:"translations,omitempty"`
	ExtraPriceCents int64             `json:"extra_price_cents"`
	IsAvailable     bool              `json:"is_available"`
	SortOrder       int               `json:"sort_order"`
}

type ModifierGroupRes struct {
	ID            int                 `json:"id"`
	Code          string              `json:"code"`
	Title         string              `json:"title"`
	Translations  e.TranslationsMap   `json:"translations,omitempty"`
	MinSelect     int                 `json:"min_select"`
	MaxSelect     int                 `json:"max_select"`
	SelectionType string              `json:"selection_type"`
	SortOrder     int                 `json:"sort_order"`
	Options       []ModifierOptionRes `json:"options"`
}

type ProductVariantRes struct {
	ID                int                `json:"id"`
	SKUCode           string             `json:"sku_code"`
	Name              string             `json:"name"`
	Description       string             `json:"description"`
	Translations      e.TranslationsMap  `json:"translations,omitempty"`
	PriceCents        int64              `json:"price_cents"`
	Stock             *int               `json:"stock"`
	IsDefault         bool               `json:"is_default"`
	IsAvailable       bool               `json:"is_available"`
	ScheduleKey       *string            `json:"schedule_key"`
	SortOrder         int                `json:"sort_order"`
	IsOrderable       bool               `json:"is_orderable"`
	UnavailableReason string             `json:"unavailable_reason,omitempty"`
	ModifierGroups    []ModifierGroupRes `json:"modifier_groups"`
}

type ProductRes struct {
	ProductID           int                 `json:"product_id"`
	ItemCode            string              `json:"item_code"`
	ProductName         string              `json:"product_name"`
	ProductDesc         string              `json:"product_desc"`
	Translations        e.TranslationsMap   `json:"translations,omitempty"`
	ProductImage        string              `json:"product_image"`
	IsFeatured          bool                `json:"is_featured"`
	Badge               string              `json:"badge,omitempty"`
	IsUpsell            bool                `json:"is_upsell"`
	IsSpicy             bool                `json:"is_spicy"`
	IsAvailable         bool                `json:"is_available"`
	SortOrder           int                 `json:"sort_order"`
	ProductCategoryID   int                 `json:"product_category_id"`
	ProductCategoryName string              `json:"product_category_name"`
	DefaultPriceCents   int64               `json:"default_price_cents"`
	Variants            []ProductVariantRes `json:"variants"`
}

func ToProductRes(product *e.Product, lang ...string) ProductRes {
	locale := ""
	if len(lang) > 0 {
		locale = lang[0]
	}

	name := localizedName(product.Name, product.Translations, locale)
	desc := localizedDesc(product.Description, product.Translations, locale)
	catName := localizedName(product.Category.Name, product.Category.Translations, locale)

	variants := make([]ProductVariantRes, 0, len(product.Variants))
	for _, v := range product.Variants {
		groups := make([]ModifierGroupRes, 0, len(v.ModifierGroups))
		for _, g := range v.ModifierGroups {
			opts := make([]ModifierOptionRes, 0, len(g.Options))
			for _, o := range g.Options {
				opts = append(opts, ModifierOptionRes{
					ID:              o.ID,
					Code:            o.Code,
					Name:            localizedName(o.Name, o.Translations, locale),
					Translations:    o.Translations,
					ExtraPriceCents: o.ExtraPriceCents,
					IsAvailable:     o.IsAvailable,
					SortOrder:       o.SortOrder,
				})
			}
			groups = append(groups, ModifierGroupRes{
				ID:            g.ID,
				Code:          g.Code,
				Title:         localizedTitle(g.Title, g.Translations, locale),
				Translations:  g.Translations,
				MinSelect:     g.MinSelect,
				MaxSelect:     g.MaxSelect,
				SelectionType: g.SelectionType(),
				SortOrder:     g.SortOrder,
				Options:       opts,
			})
		}
		variants = append(variants, ProductVariantRes{
			ID:                v.ID,
			SKUCode:           v.SKUCode,
			Name:              localizedName(v.Name, v.Translations, locale),
			Description:       localizedDesc(v.Description, v.Translations, locale),
			Translations:      v.Translations,
			PriceCents:        v.PriceCents,
			Stock:             v.Stock,
			IsDefault:         v.IsDefault,
			IsAvailable:       v.IsAvailable,
			ScheduleKey:       v.ScheduleKey,
			SortOrder:         v.SortOrder,
			IsOrderable:       v.IsOrderable,
			UnavailableReason: v.UnavailableReason,
			ModifierGroups:    groups,
		})
	}

	var defaultPrice int64
	if def := product.DefaultVariant(); def != nil {
		defaultPrice = def.PriceCents
	}

	return ProductRes{
		ProductID:           product.ID,
		ItemCode:            product.ItemCode,
		ProductName:         name,
		ProductDesc:         desc,
		Translations:        product.Translations,
		ProductImage:        product.ImageURL,
		IsFeatured:          product.IsFeatured,
		Badge:               product.Badge,
		IsUpsell:            product.IsUpsell,
		IsSpicy:             product.IsSpicy,
		IsAvailable:         product.IsAvailable,
		SortOrder:           product.SortOrder,
		ProductCategoryID:   product.CategoryID,
		ProductCategoryName: catName,
		DefaultPriceCents:   defaultPrice,
		Variants:            variants,
	}
}

func localizedName(fallback string, t e.TranslationsMap, locale string) string {
	if locale != "" && t != nil {
		if lt, ok := t[locale]; ok && lt.Name != "" {
			return lt.Name
		}
	}
	return fallback
}

func localizedTitle(fallback string, t e.TranslationsMap, locale string) string {
	if locale != "" && t != nil {
		if lt, ok := t[locale]; ok && lt.Title != "" {
			return lt.Title
		}
	}
	return fallback
}

func localizedDesc(fallback string, t e.TranslationsMap, locale string) string {
	if locale != "" && t != nil {
		if lt, ok := t[locale]; ok && lt.Description != "" {
			return lt.Description
		}
	}
	return fallback
}
