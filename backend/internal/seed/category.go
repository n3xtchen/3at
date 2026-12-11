package seed

import (
	"gorm.io/gorm"

	m "github.com/n3xtchen/gin-3at/internal/model"
)

// CategorySeed is a slice of Category objects used for seeding the database.
var CategorySeed = []m.Category{
	{
		Model:       gorm.Model{ID: 1},
		Name:        "Fresh Salads",
		Description: "Crisp greens, grain bowls and healthy dressings",
	},
	{
		Model:       gorm.Model{ID: 2},
		Name:        "Artisan Bakery",
		Description: "Freshly baked sourdough, croissants and pastries",
	},
	{
		Model:       gorm.Model{ID: 3},
		Name:        "Craft Beverages",
		Description: "Specialty coffee, cold-pressed juices and teas",
	},
	{
		Model:       gorm.Model{ID: 4},
		Name:        "Hot Meals",
		Description: "Chef-prepared pasta, burgers and warm bowls",
	},
}
