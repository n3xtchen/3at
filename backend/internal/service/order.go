package service

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

type OrderService interface {
	CreateOrder(order *e.Order) error
	GetOrderDetail(orderID int) (*e.Order, error)
	ListOrdersByBuyerID(buyerID int) ([]*e.Order, error)
}

type OrderServiceImp struct {
	db        *gorm.DB
	OrderRepo repo.OrderRepository
}

func NewOrderService(db *gorm.DB, orderRepo repo.OrderRepository) OrderService {
	return &OrderServiceImp{
		db:        db,
		OrderRepo: orderRepo,
	}
}

// CreateOrder builds an order from current database prices and stock. Values
// supplied by the client for amount and price are deliberately ignored.
func (s *OrderServiceImp) CreateOrder(order *e.Order) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		return createOrderTx(tx, order)
	})
}

func createOrderTx(tx *gorm.DB, order *e.Order) error {
	if order == nil || order.BuyerID <= 0 || len(order.Items) == 0 {
		return ErrInvalidOrder
	}

	requested := make(map[int]int, len(order.Items))
	for _, item := range order.Items {
		if item.ProductID <= 0 || item.Quantity <= 0 {
			return ErrInvalidOrder
		}
		requested[item.ProductID] += item.Quantity
	}

	// Lock products in deterministic ascending ID order to prevent concurrent deadlocks.
	productIDs := make([]int, 0, len(requested))
	for productID := range requested {
		productIDs = append(productIDs, productID)
	}
	sort.Ints(productIDs)

	products := make(map[int]m.Product, len(requested))
	total := 0.0
	for _, productID := range productIDs {
		quantity := requested[productID]
		var product m.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, productID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductNotFound
			}
			return err
		}
		if product.Stock < quantity {
			return ErrInsufficientStock
		}
		products[productID] = product
		total += product.Price * float64(quantity)
	}
	total = math.Round(total*100) / 100

	addressModel := m.FromEntityAddress(order.Address)
	addressModel.UserID = order.BuyerID
	if err := tx.Create(&addressModel).Error; err != nil {
		return err
	}

	orderModel := &m.Order{
		OrderNum:  fmt.Sprintf("%d-%d", time.Now().UnixNano(), order.BuyerID),
		BuyerID:   uint(order.BuyerID),
		AddressID: addressModel.ID,
		Amount:    total,
		Status:    uint(e.OrderStatusUnpaid),
	}
	if err := tx.Create(orderModel).Error; err != nil {
		return err
	}

	for _, productID := range productIDs {
		quantity := requested[productID]
		product := products[productID]
		orderItem := &m.OrderItem{
			OrderID:   orderModel.ID,
			ProductID: product.ID,
			Price:     product.Price,
			Quantity:  quantity,
		}
		if err := tx.Create(orderItem).Error; err != nil {
			return err
		}
		if err := tx.Model(&m.Product{}).
			Where("id = ?", product.ID).
			Update("stock", gorm.Expr("stock - ?", quantity)).Error; err != nil {
			return err
		}
	}

	for _, productID := range productIDs {
		purchasedQuantity := requested[productID]
		var cartItem m.CartItem
		err := tx.Where("user_id = ? AND product_id = ?", order.BuyerID, productID).First(&cartItem).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if cartItem.Quantity > purchasedQuantity {
			if err := tx.Model(&cartItem).Update("quantity", cartItem.Quantity-purchasedQuantity).Error; err != nil {
				return err
			}
			continue
		}
		// Hard delete is intentional: CartItem has a unique user/product index,
		// so a soft-deleted row would prevent the user from adding it again.
		if err := tx.Unscoped().Delete(&cartItem).Error; err != nil {
			return err
		}
	}

	order.ID = int(orderModel.ID)
	order.OrderNumber = orderModel.OrderNum
	order.AddressID = int(addressModel.ID)
	order.Amount = total
	order.Status = e.OrderStatusUnpaid
	return nil
}

func (s *OrderServiceImp) GetOrderDetail(orderID int) (*e.Order, error) {
	return s.OrderRepo.GetDetailByID(orderID)
}

func (s *OrderServiceImp) ListOrdersByBuyerID(buyerID int) ([]*e.Order, error) {
	return s.OrderRepo.ListByBuyerID(buyerID)
}
