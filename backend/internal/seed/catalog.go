package seed

import (
	m "github.com/n3xtchen/gin-3at/internal/model"
)

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }

var StoreScheduleSeed = []m.StoreSchedule{
	{
		// Open 24/7 in unit/integration test seed so ASAP order tests do not flake by wall-clock time.
		ScheduleKey: "store_hours",
		Timezone:    "America/New_York",
		Rules: []m.ScheduleRule{
			{
				Days:  []int{1, 2, 3, 4, 5, 6, 7},
				Start: "00:00",
				End:   "24:00",
			},
		},
	},
	{
		ScheduleKey: "lunch_window",
		Timezone:    "America/New_York",
		Rules: []m.ScheduleRule{
			{
				Days:  []int{1, 2, 3, 4, 5},
				Start: "11:00",
				End:   "15:00",
			},
		},
	},
}

var ModifierGroupSeed = []m.ModifierGroup{
	{
		ID:           1,
		Code:         "dumpling_style",
		Title:        "Preparation",
		Translations: m.TranslationsMap{"zh": {Title: "做法"}},
		MinSelect:    1,
		MaxSelect:    1,
	},
	{
		ID:           2,
		Code:         "spice_level",
		Title:        "Spice Level",
		Translations: m.TranslationsMap{"zh": {Title: "辣度"}},
		MinSelect:    0,
		MaxSelect:    1,
	},
	{
		ID:           3,
		Code:         "lunch_side",
		Title:        "Lunch Side",
		Translations: m.TranslationsMap{"zh": {Title: "午市配餐"}},
		MinSelect:    1,
		MaxSelect:    1,
	},
	{
		ID:           4,
		Code:         "dinner_side_fixed",
		Title:        "Included Side",
		Translations: m.TranslationsMap{"zh": {Title: "晚市固定配餐"}},
		MinSelect:    1,
		MaxSelect:    1,
	},
	{
		ID:           5,
		Code:         "happy_meal_side",
		Title:        "Side Choice",
		Translations: m.TranslationsMap{"zh": {Title: "配餐选择"}},
		MinSelect:    1,
		MaxSelect:    1,
	},
}

var ModifierOptionSeed = []m.ModifierOption{
	// dumpling_style (GroupID=1)
	{ID: 1, GroupID: 1, Code: "dumpling_fried", Name: "Fried", Translations: m.TranslationsMap{"zh": {Name: "煎饺"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 1},
	{ID: 2, GroupID: 1, Code: "dumpling_steamed", Name: "Steamed", Translations: m.TranslationsMap{"zh": {Name: "蒸饺"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 2},

	// spice_level (GroupID=2)
	{ID: 3, GroupID: 2, Code: "spice_mild", Name: "Mild", Translations: m.TranslationsMap{"zh": {Name: "微辣"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 1},
	{ID: 4, GroupID: 2, Code: "spice_regular", Name: "Regular", Translations: m.TranslationsMap{"zh": {Name: "中辣"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 2},
	{ID: 5, GroupID: 2, Code: "spice_spicy", Name: "Spicy", Translations: m.TranslationsMap{"zh": {Name: "特辣"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 3},

	// lunch_side (GroupID=3)
	{ID: 6, GroupID: 3, Code: "lunch_pork_fried_rice", Name: "Pork Fried Rice", Translations: m.TranslationsMap{"zh": {Name: "叉烧炒饭"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 1},
	{ID: 7, GroupID: 3, Code: "lunch_soda_coke", Name: "Coke", Translations: m.TranslationsMap{"zh": {Name: "可乐"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 2},

	// dinner_side_fixed (GroupID=4)
	{ID: 8, GroupID: 4, Code: "dinner_fixed_pfr_eggroll", Name: "Pork Fried Rice & Egg Roll", Translations: m.TranslationsMap{"zh": {Name: "叉烧炒饭 + 春卷"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 1},

	// happy_meal_side (GroupID=5)
	{ID: 9, GroupID: 5, Code: "hm_plain", Name: "Plain", Translations: m.TranslationsMap{"zh": {Name: "单点"}}, ExtraPriceCents: 0, IsAvailable: true, SortOrder: 1},
	{ID: 10, GroupID: 5, Code: "hm_fried_rice", Name: "w. Fried Rice", Translations: m.TranslationsMap{"zh": {Name: "配炒饭"}}, ExtraPriceCents: 75, IsAvailable: true, SortOrder: 2},
	{ID: 11, GroupID: 5, Code: "hm_french_fries", Name: "w. French Fries", Translations: m.TranslationsMap{"zh": {Name: "配薯条"}}, ExtraPriceCents: 75, IsAvailable: true, SortOrder: 3},
}

var ProductVariantSeed = []m.ProductVariant{
	// Product 1: 1 Roast Pork Egg Roll (SINGLE, unlimited stock)
	{ID: 1, ProductID: 1, SKUCode: "1_std", Name: "Regular", PriceCents: 195, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},

	// Product 2: 14 Pork Dumplings (8) (SINGLE + dumpling_style, limited stock=10)
	{ID: 2, ProductID: 2, SKUCode: "14_std", Name: "Regular (8)", PriceCents: 775, Stock: intPtr(10), IsDefault: true, IsAvailable: true, SortOrder: 1},

	// Product 3: 62 Curry Chicken w. Onion (SIZED + spice_level, unlimited stock)
	{ID: 3, ProductID: 3, SKUCode: "62_sm", Name: "Pt.", PriceCents: 850, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 4, ProductID: 3, SKUCode: "62_lg", Name: "Qt.", PriceCents: 1295, Stock: nil, IsDefault: false, IsAvailable: true, SortOrder: 2},

	// Product 4: L17 General Tso's Chicken (COMBO_PLATTER, Dinner is default)
	{ID: 5, ProductID: 4, SKUCode: "L17_lunch", Name: "Lunch Platter", PriceCents: 895, Stock: nil, IsDefault: false, IsAvailable: true, ScheduleKey: strPtr("lunch_window"), SortOrder: 1},
	{ID: 6, ProductID: 4, SKUCode: "L17_dinner", Name: "Dinner Platter", PriceCents: 1150, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 2},

	// Product 5: A1 Fried Shrimp & Crab Stick (FIXED_COMBO + happy_meal_side, limited stock=20)
	{ID: 7, ProductID: 5, SKUCode: "A1_combo", Name: "Combo", PriceCents: 850, Stock: intPtr(20), IsDefault: true, IsAvailable: true, SortOrder: 1},

	// Product 6: 7 Bar-B-Q Spare Ribs (SIZED, limited stock)
	{ID: 8, ProductID: 6, SKUCode: "7_sm", Name: "Small (4)", PriceCents: 895, Stock: intPtr(15), IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 9, ProductID: 6, SKUCode: "7_lg", Name: "Large (8)", PriceCents: 1395, Stock: intPtr(5), IsDefault: false, IsAvailable: true, SortOrder: 2},
}

var VariantModifierGroupSeed = []m.VariantModifierGroup{
	// Pork Dumplings -> dumpling_style
	{VariantID: 2, ModifierGroupID: 1, SortOrder: 1},
	// Curry Chicken Pt. & Qt. -> spice_level
	{VariantID: 3, ModifierGroupID: 2, SortOrder: 1},
	{VariantID: 4, ModifierGroupID: 2, SortOrder: 1},
	// General Tso's Lunch -> spice_level, lunch_side
	{VariantID: 5, ModifierGroupID: 2, SortOrder: 1},
	{VariantID: 5, ModifierGroupID: 3, SortOrder: 2},
	// General Tso's Dinner -> spice_level, dinner_side_fixed
	{VariantID: 6, ModifierGroupID: 2, SortOrder: 1},
	{VariantID: 6, ModifierGroupID: 4, SortOrder: 2},
	// A1 Happy Meal -> happy_meal_side
	{VariantID: 7, ModifierGroupID: 5, SortOrder: 1},
}
