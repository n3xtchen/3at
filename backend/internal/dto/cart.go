package dto

import e "github.com/n3xtchen/gin-3at/internal/domain/entity"

type AddCartItemReq struct {
	VariantID           int                       `json:"variant_id" binding:"required,gt=0"`
	Quantity            int                       `json:"quantity" binding:"required,gt=0"`
	SelectedModifiers   []e.CartModifierSelection `json:"selected_modifiers"`
	SpecialInstructions string                    `json:"special_instructions"`
}

type UpdateCartItemReq struct {
	ItemID   int `json:"item_id" binding:"required,gt=0"`
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type DeleteCartItemReq struct {
	ItemID int `json:"item_id" binding:"required,gt=0"`
}

type CartModifierRes struct {
	GroupID         uint              `json:"group_id"`
	GroupCode       string            `json:"group_code"`
	GroupTitle      string            `json:"group_title"`
	OptionID        uint              `json:"option_id"`
	OptionName      string            `json:"option_name"`
	Translations    e.TranslationsMap `json:"translations,omitempty"`
	ExtraPriceCents int64             `json:"extra_price_cents"`
}

type CartItemRes struct {
	ID                  int               `json:"id"`
	ProductID           int               `json:"product_id"`
	VariantID           int               `json:"variant_id"`
	ItemCode            string            `json:"item_code"`
	ProductName         string            `json:"product_name"`
	VariantName         string            `json:"variant_name"`
	ImageURL            string            `json:"image_url"`
	OptionsHash         string            `json:"options_hash"`
	SelectedModifiers   []CartModifierRes `json:"selected_modifiers"`
	SpecialInstructions string            `json:"special_instructions"`
	BasePriceCents      int64             `json:"base_price_cents"`
	ModifiersPriceCents int64             `json:"modifiers_price_cents"`
	UnitPriceCents      int64             `json:"unit_price_cents"`
	Quantity            int               `json:"quantity"`
	SubtotalCents       int64             `json:"subtotal_cents"`
	ScheduleKey         *string           `json:"schedule_key,omitempty"`
	IsOrderable         bool              `json:"is_orderable"`
	UnavailableReason   string            `json:"unavailable_reason,omitempty"`
}

type CartRes struct {
	Items         []CartItemRes `json:"items"`
	TotalQuantity int           `json:"total_quantity"`
	SubtotalCents int64         `json:"subtotal_cents"`
}

func ToCartItemRes(item *e.CartItem) CartItemRes {
	type optInfo struct {
		group  e.ModifierGroup
		option e.ModifierOption
	}
	optMap := make(map[uint]optInfo)
	for _, g := range item.Variant.ModifierGroups {
		for _, o := range g.Options {
			optMap[uint(o.ID)] = optInfo{group: g, option: o}
		}
	}

	resolvedMods := make([]CartModifierRes, 0, len(item.SelectedModifiers))
	var modsPriceCents int64
	for _, sel := range item.SelectedModifiers {
		if info, ok := optMap[sel.OptionID]; ok {
			modsPriceCents += info.option.ExtraPriceCents
			resolvedMods = append(resolvedMods, CartModifierRes{
				GroupID:         uint(info.group.ID),
				GroupCode:       info.group.Code,
				GroupTitle:      info.group.Title,
				OptionID:        uint(info.option.ID),
				OptionName:      info.option.Name,
				Translations:    info.option.Translations,
				ExtraPriceCents: info.option.ExtraPriceCents,
			})
		} else {
			resolvedMods = append(resolvedMods, CartModifierRes{
				GroupID:  sel.GroupID,
				OptionID: sel.OptionID,
			})
		}
	}

	basePrice := item.Variant.PriceCents
	unitPrice := basePrice + modsPriceCents
	subtotal := unitPrice * int64(item.Quantity)

	var productID int
	var itemCode, productName, imageURL string
	if item.Variant.Product != nil {
		productID = item.Variant.Product.ID
		itemCode = item.Variant.Product.ItemCode
		productName = item.Variant.Product.Name
		imageURL = item.Variant.Product.ImageURL
	} else {
		productID = item.Variant.ProductID
	}

	return CartItemRes{
		ID:                  item.ID,
		ProductID:           productID,
		VariantID:           item.VariantID,
		ItemCode:            itemCode,
		ProductName:         productName,
		VariantName:         item.Variant.Name,
		ImageURL:            imageURL,
		OptionsHash:         item.OptionsHash,
		SelectedModifiers:   resolvedMods,
		SpecialInstructions: item.SpecialInstructions,
		BasePriceCents:      basePrice,
		ModifiersPriceCents: modsPriceCents,
		UnitPriceCents:      unitPrice,
		Quantity:            item.Quantity,
		SubtotalCents:       subtotal,
		ScheduleKey:         item.Variant.ScheduleKey,
		IsOrderable:         item.IsOrderable,
		UnavailableReason:   item.UnavailableReason,
	}
}

func ToCartRes(items []*e.CartItem) CartRes {
	response := CartRes{Items: make([]CartItemRes, 0, len(items))}
	for _, item := range items {
		itemResponse := ToCartItemRes(item)
		response.Items = append(response.Items, itemResponse)
		response.TotalQuantity += item.Quantity
		response.SubtotalCents += itemResponse.SubtotalCents
	}
	return response
}
