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

	// Product 7: 3 Crab Rangoon (6)
	{ID: 10, ProductID: 7, SKUCode: "3_std", Name: "Regular (6)", PriceCents: 650, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},

	// Product 8: 9 Crispy Chicken Wings (6)
	{ID: 11, ProductID: 8, SKUCode: "9_std", Name: "Regular (6)", PriceCents: 825, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},

	// Product 9: 64 Sesame Chicken
	{ID: 12, ProductID: 9, SKUCode: "64_sm", Name: "Pt.", PriceCents: 895, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 13, ProductID: 9, SKUCode: "64_lg", Name: "Qt.", PriceCents: 1350, Stock: nil, IsDefault: false, IsAvailable: true, SortOrder: 2},

	// Product 10: 68 Broccoli Beef
	{ID: 14, ProductID: 10, SKUCode: "68_sm", Name: "Pt.", PriceCents: 925, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 15, ProductID: 10, SKUCode: "68_lg", Name: "Qt.", PriceCents: 1395, Stock: nil, IsDefault: false, IsAvailable: true, SortOrder: 2},

	// Product 11: 71 Kung Pao Chicken
	{ID: 16, ProductID: 11, SKUCode: "71_sm", Name: "Pt.", PriceCents: 875, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 17, ProductID: 11, SKUCode: "71_lg", Name: "Qt.", PriceCents: 1325, Stock: nil, IsDefault: false, IsAvailable: true, SortOrder: 2},

	// Product 12: L12 Sweet & Sour Chicken
	{ID: 18, ProductID: 12, SKUCode: "L12_lunch", Name: "Lunch Platter", PriceCents: 875, Stock: nil, IsDefault: false, IsAvailable: true, ScheduleKey: strPtr("lunch_window"), SortOrder: 1},
	{ID: 19, ProductID: 12, SKUCode: "L12_dinner", Name: "Dinner Platter", PriceCents: 1125, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 2},

	// Product 13: L19 Pepper Steak w. Onion
	{ID: 20, ProductID: 13, SKUCode: "L19_lunch", Name: "Lunch Platter", PriceCents: 925, Stock: nil, IsDefault: false, IsAvailable: true, ScheduleKey: strPtr("lunch_window"), SortOrder: 1},
	{ID: 21, ProductID: 13, SKUCode: "L19_dinner", Name: "Dinner Platter", PriceCents: 1195, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 2},

	// Product 14: A2 Crispy Chicken Nuggets (8)
	{ID: 22, ProductID: 14, SKUCode: "A2_combo", Name: "Combo", PriceCents: 795, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},

	// Product 15: B1 Iced Matcha Latte
	{ID: 23, ProductID: 15, SKUCode: "B1_reg", Name: "Regular (16 oz)", PriceCents: 495, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 24, ProductID: 15, SKUCode: "B1_lg", Name: "Large (24 oz)", PriceCents: 595, Stock: nil, IsDefault: false, IsAvailable: true, SortOrder: 2},

	// Product 16: 31 House Special Fried Rice
	{ID: 25, ProductID: 16, SKUCode: "31_sm", Name: "Pt.", PriceCents: 795, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 26, ProductID: 16, SKUCode: "31_lg", Name: "Qt.", PriceCents: 1195, Stock: nil, IsDefault: false, IsAvailable: true, SortOrder: 2},

	// Product 17: 42 Roast Pork Lo Mein
	{ID: 27, ProductID: 17, SKUCode: "42_sm", Name: "Pt.", PriceCents: 775, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
	{ID: 28, ProductID: 17, SKUCode: "42_lg", Name: "Qt.", PriceCents: 1150, Stock: nil, IsDefault: false, IsAvailable: true, SortOrder: 2},

	// Product 18: 45 Shrimp Pad Thai
	{ID: 29, ProductID: 18, SKUCode: "45_std", Name: "Regular", PriceCents: 1295, Stock: nil, IsDefault: true, IsAvailable: true, SortOrder: 1},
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
	// Broccoli Beef -> spice_level
	{VariantID: 14, ModifierGroupID: 2, SortOrder: 1},
	{VariantID: 15, ModifierGroupID: 2, SortOrder: 1},
	// Kung Pao Chicken -> spice_level
	{VariantID: 16, ModifierGroupID: 2, SortOrder: 1},
	{VariantID: 17, ModifierGroupID: 2, SortOrder: 1},
	// Sweet & Sour Chicken Lunch/Dinner -> lunch_side / dinner_side_fixed
	{VariantID: 18, ModifierGroupID: 3, SortOrder: 1},
	{VariantID: 19, ModifierGroupID: 4, SortOrder: 1},
	// Pepper Steak Lunch/Dinner -> lunch_side / dinner_side_fixed
	{VariantID: 20, ModifierGroupID: 3, SortOrder: 1},
	{VariantID: 21, ModifierGroupID: 4, SortOrder: 1},
	// A2 Chicken Nuggets -> happy_meal_side
	{VariantID: 22, ModifierGroupID: 5, SortOrder: 1},
	// Shrimp Pad Thai -> spice_level
	{VariantID: 29, ModifierGroupID: 2, SortOrder: 1},
}
