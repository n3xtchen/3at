package dto

import "time"

import (
	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

// OrderItem represents an item in an order.
type CreateOrderItemReq struct {
	ProductID int     `json:"product_id" binding:"required"`     // ID of the Product
	Quantity  int     `json:"quantity" binding:"required,min=1"` // Quantity of the product in the Order
	Price     float64 `json:"price"`                             // Deprecated client hint; server always reloads the product price
}

func (c *CreateOrderItemReq) ToEntity() e.OrderItem {
	return e.OrderItem{
		ProductID: c.ProductID,
		Quantity:  c.Quantity,
		Price:     c.Price,
	}
}

// Order Create Request
// includes details about the order, Address, and OrderItems.
type CreateOrderReq struct {
	Amount     float64              `json:"amount"` // Deprecated client hint; server always recalculates the amount
	Address    CreateAddressReq     `json:"address" binding:"required"`
	OrderItems []CreateOrderItemReq `json:"order_items" binding:"required"`
}

func (c CreateOrderReq) ToEntity() *e.Order {
	items := make([]e.OrderItem, len(c.OrderItems))
	for i, item := range c.OrderItems {
		items[i] = item.ToEntity()
	}

	order := &e.Order{
		Amount:  c.Amount,
		Address: c.Address.ToEntity(),
		Items:   items,
	}

	return order
}

// Order Update Request
type UpdateOrderReq struct {
	OrderID int              `json:"order_id" binding:"required"` // ID of the Order to Update
	Status  int              `json:"status" binding:"required"`   // New status of the OrderID
	Address CreateAddressReq `json:"address" binding:"required"`  // Updated Address Details
	// Note: OrderItems are not included in the update request as they are typically not modified after creation.
}

// Order Details Request
type GetOrderByIDReq struct {
	OrderID uint `json:"order_id" binding:"required"` // ID of the Order to retrieves
}

type OrderAddressRes struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

type OrderItemRes struct {
	ID          int     `json:"id"`
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
	Total       float64 `json:"total"`
}

type OrderRes struct {
	ID          int             `json:"id"`
	OrderNumber string          `json:"order_number"`
	BuyerID     int             `json:"buyer_id"`
	Address     OrderAddressRes `json:"address"`
	Amount      float64         `json:"amount"`
	Status      int             `json:"status"`
	Items       []OrderItemRes  `json:"items"`
	CreatedAt   time.Time       `json:"created_at"`
}

func ToOrderRes(order *e.Order) OrderRes {
	items := make([]OrderItemRes, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, OrderItemRes{
			ID: item.ID, ProductID: item.ProductID, ProductName: item.ProductName,
			Quantity: item.Quantity, Price: item.Price, Total: item.Total,
		})
	}
	return OrderRes{
		ID: order.ID, OrderNumber: order.OrderNumber, BuyerID: order.BuyerID,
		Address: OrderAddressRes{Name: order.Address.Name, Phone: order.Address.Phone, Address: order.Address.Address},
		Amount:  order.Amount, Status: int(order.Status), Items: items, CreatedAt: order.CreatedAt,
	}
}
