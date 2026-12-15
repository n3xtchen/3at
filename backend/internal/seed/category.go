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
		Translations: m.TranslationsMap{"zh": {Name: "開胃菜", Description: "春卷、水餃、叉燒排骨等經典前菜"}},
		SortOrder:    1,
		IsActive:     true,
	},
	{
		ID:           2,
		Slug:         "chicken",
		Name:         "Chicken",
		Description:  "Classic wok-tossed chicken entrees",
		Translations: m.TranslationsMap{"zh": {Name: "雞肉類"}},
		SortOrder:    2,
		IsActive:     true,
	},
	{
		ID:           3,
		Slug:         "combination-platters",
		Name:         "Combination Platters",
		Description:  "Lunch and dinner platters served with pork fried rice",
		Translations: m.TranslationsMap{"zh": {Name: "午晚特價餐"}},
		SortOrder:    3,
		IsActive:     true,
	},
	{
		ID:           4,
		Slug:         "happy-meals",
		Name:         "Happy Meals",
		Description:  "Value twin combos with optional fried rice or fries",
		Translations: m.TranslationsMap{"zh": {Name: "快樂套餐"}},
		SortOrder:    4,
		IsActive:     true,
	},
}
