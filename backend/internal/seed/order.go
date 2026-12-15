package seed

import (
	"gorm.io/gorm"

	m "github.com/n3xtchen/gin-3at/internal/model"
)

var OrderSeed = []m.Order{
	{
		Model:         gorm.Model{ID: 1},
		OrderNum:      "ORD123456789",
		BuyerID:       1,
		AddressID:     1,
		SubtotalCents: 1165,
		TotalCents:    1165,
		Status:        2,
	},
	{
		Model:         gorm.Model{ID: 2},
		OrderNum:      "ORD987654321",
		BuyerID:       1,
		AddressID:     2,
		SubtotalCents: 2550,
		TotalCents:    2550,
		Status:        1,
	},
}
