package seed

import (
	"gorm.io/gorm"

	m "github.com/n3xtchen/gin-3at/internal/model"
)

// ProductSeed is a slice of Product objects used for seeding the database.
var ProductSeed = []m.Product{
	{
		Model:       gorm.Model{ID: 1},
		Name:        "Avocado Quinoa Bowl",
		Description: "Organic avocado, tri-color quinoa, roasted chickpeas and lemon herb dressing",
		Price:       14.90,
		Stock:       25,
		CategoryID:  1,
		ImageURL:    "/images/demo/avocado-quinoa-bowl.svg",
	},
	{
		Model:       gorm.Model{ID: 2},
		Name:        "Butter Croissant Box",
		Description: "Flaky French-style butter croissants baked fresh every morning (4 pcs)",
		Price:       12.50,
		Stock:       18,
		CategoryID:  2,
		ImageURL:    "/images/demo/butter-croissant.svg",
	},
	{
		Model:       gorm.Model{ID: 3},
		Name:        "Iced Matcha Latte",
		Description: "Ceremonial grade Uji matcha whisked with chilled oat milk",
		Price:       6.80,
		Stock:       40,
		CategoryID:  3,
		ImageURL:    "/images/demo/iced-matcha-latte.svg",
	},
	{
		Model:       gorm.Model{ID: 4},
		Name:        "Truffle Mushroom Pasta",
		Description: "Handmade tagliatelle with roasted cremini mushrooms and black truffle cream",
		Price:       18.90,
		Stock:       15,
		CategoryID:  4,
		ImageURL:    "/images/demo/truffle-pasta.svg",
	},
	{
		Model:       gorm.Model{ID: 5},
		Name:        "Wagyu Smash Burger",
		Description: "Double seared wagyu patty, aged cheddar and caramelized onions on brioche",
		Price:       16.50,
		Stock:       20,
		CategoryID:  4,
		ImageURL:    "/images/demo/wagyu-burger.svg",
	},
	{
		Model:       gorm.Model{ID: 6},
		Name:        "Cold-Pressed Berry Juice",
		Description: "Fresh strawberry, blueberry, pomegranate and mint cold-pressed daily",
		Price:       7.50,
		Stock:       30,
		CategoryID:  3,
		ImageURL:    "/images/demo/berry-juice.svg",
	},
}
