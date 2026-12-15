package dao

import (
	"context"
	"testing"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	m "github.com/n3xtchen/gin-3at/internal/model"
	"gorm.io/gorm"
)

func TestOrderDaoCreateOrder(t *testing.T) {
	var myOrder e.Order

	err := db.Transaction(func(tx *gorm.DB) error {
		orderDao := NewOrderDao(tx)

		address := m.Address{
			UserID:  1,
			Name:    "n3xtchen",
			Phone:   "1231231234",
			Address: "123 Test St",
		}

		items := []m.OrderItem{
			{
				ProductID:           1,
				VariantID:           1,
				ItemCode:            "1",
				ProductName:         "Roast Pork Egg Roll",
				VariantName:         "Regular",
				SelectedModifiers:   []m.OrderModifierSnapshot{},
				BasePriceCents:      195,
				ModifiersPriceCents: 0,
				UnitPriceCents:      195,
				Quantity:            2,
				SubtotalCents:       390,
			},
			{
				ProductID:           2,
				VariantID:           2,
				ItemCode:            "14",
				ProductName:         "Pork Dumplings (8)",
				VariantName:         "Regular (8)",
				SelectedModifiers:   []m.OrderModifierSnapshot{},
				StockDeductedQty:    1,
				BasePriceCents:      775,
				ModifiersPriceCents: 0,
				UnitPriceCents:      775,
				Quantity:            1,
				SubtotalCents:       775,
			},
		}

		order := m.Order{
			BuyerID:       1,
			Status:        2,
			Address:       address,
			SubtotalCents: 1165,
			TotalCents:    1165,
			Items:         items,
		}

		orderEntity := order.ToEntity()
		err := orderDao.Save(context.Background(), &orderEntity)
		myOrder = orderEntity
		return err
	})

	if err != nil {
		t.Errorf("Failed to create order: %v", err)
		return
	}

	if myOrder.ID == 0 || myOrder.TotalCents != 1165 {
		t.Fatalf("unexpected saved order: %+v", myOrder)
	}
}

func TestOrderDaoGetOrderByID(t *testing.T) {
	orderDao := NewOrderDao(db)

	order, err := orderDao.GetDetailByID(1)
	if err != nil {
		t.Fatalf("Failed to get order by ID 1: %v", err)
	}
	if order == nil || len(order.Items) == 0 {
		t.Fatalf("Expected order 1 with items, got %+v", order)
	}
}
