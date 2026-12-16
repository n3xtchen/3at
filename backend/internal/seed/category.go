package seed

import (
	m "github.com/n3xtchen/gin-3at/internal/model"
)

var CategorySeed = []m.Category{
	{
		ID:           1,
		Slug:         "appetizers",
		Name:         "Appetizers",
		Description:  "Crispy starters, egg rolls, dumplings and ribs",
		Translations: m.TranslationsMap{"zh": {Name: "开胃前菜", Description: "春卷、水饺、炸蟹角与叉烧排骨等经典前菜"}},
		SortOrder:    1,
		IsActive:     true,
	},
	{
		ID:           2,
		Slug:         "chicken",
		Name:         "Wok Entrees",
		Description:  "Classic wok-tossed chicken and beef entrees",
		Translations: m.TranslationsMap{"zh": {Name: "招牌小炒", Description: "现点现炒的经典鸡肉与牛肉主菜"}},
		SortOrder:    2,
		IsActive:     true,
	},
	{
		ID:           3,
		Slug:         "combination-platters",
		Name:         "Combination Platters",
		Description:  "Lunch and dinner platters served with pork fried rice",
		Translations: m.TranslationsMap{"zh": {Name: "午晚特价餐", Description: "午市与晚市精选套餐，配叉烧炒饭或饮品"}},
		SortOrder:    3,
		IsActive:     true,
	},
	{
		ID:           4,
		Slug:         "happy-meals",
		Name:         "Combos & Drinks",
		Description:  "Value twin combos and refreshing house beverages",
		Translations: m.TranslationsMap{"zh": {Name: "超值套餐与饮品", Description: "双拼超值套餐与招牌冰饮"}},
		SortOrder:    4,
		IsActive:     true,
	},
	{
		ID:           5,
		Slug:         "rice-noodles",
		Name:         "Fried Rice & Lo Mein",
		Description:  "Wok-seared fried rice and classic soft noodles",
		Translations: m.TranslationsMap{"zh": {Name: "炒饭与捞面", Description: "锅气十足的招牌炒饭与经典捞面"}},
		SortOrder:    5,
		IsActive:     true,
	},
}
