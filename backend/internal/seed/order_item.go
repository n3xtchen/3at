package seed

import (
	m "github.com/n3xtchen/gin-3at/internal/model"
)

var OrderItemSeed = []m.OrderItem{
	{
		ID:                  1,
		OrderID:             1,
		ProductID:           1,
		VariantID:           1,
		ItemCode:            "1",
		ProductName:         "Roast Pork Egg Roll",
		VariantName:         "Regular",
		SelectedModifiers:   []m.OrderModifierSnapshot{},
		StockDeductedQty:    0,
		BasePriceCents:      195,
		ModifiersPriceCents: 0,
		UnitPriceCents:      195,
		Quantity:            2,
		SubtotalCents:       390,
	},
	{
		ID:                  2,
		OrderID:             1,
		ProductID:           2,
		VariantID:           2,
		ItemCode:            "14",
		ProductName:         "Pork Dumplings (8)",
		VariantName:         "Regular (8)",
		SelectedModifiers:   []m.OrderModifierSnapshot{{GroupID: 1, GroupCode: "dumpling_style", GroupTitle: "Preparation", OptionID: 1, OptionName: "Fried", ExtraPriceCents: 0}},
		StockDeductedQty:    1,
		BasePriceCents:      775,
		ModifiersPriceCents: 0,
		UnitPriceCents:      775,
		Quantity:            1,
		SubtotalCents:       775,
	},
	{
		ID:                  3,
		OrderID:             2,
		ProductID:           3,
		VariantID:           3,
		ItemCode:            "62",
		ProductName:         "Curry Chicken w. Onion",
		VariantName:         "Pt.",
		SelectedModifiers:   []m.OrderModifierSnapshot{},
		StockDeductedQty:    0,
		BasePriceCents:      850,
		ModifiersPriceCents: 0,
		UnitPriceCents:      850,
		Quantity:            3,
		SubtotalCents:       2550,
	},
}
