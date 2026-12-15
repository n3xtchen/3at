package dto

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type CreateOrderItemReq struct {
	VariantID           int                       `json:"variant_id" binding:"required,gt=0"`
	Quantity            int                       `json:"quantity" binding:"required,min=1"`
	SelectedModifiers   []e.CartModifierSelection `json:"selected_modifiers"`
	SpecialInstructions string                    `json:"special_instructions"`
}

func (c *CreateOrderItemReq) ToEntity() e.OrderItem {
	return e.OrderItem{
		VariantID:           c.VariantID,
		Quantity:            c.Quantity,
		RequestModifiers:    c.SelectedModifiers,
		SpecialInstructions: c.SpecialInstructions,
	}
}

type CreateOrderReq struct {
	Address    CreateAddressReq     `json:"address" binding:"required"`
	OrderItems []CreateOrderItemReq `json:"order_items" binding:"required,min=1"`
	TipCents   int64                `json:"tip_cents"`
	IsDelivery bool                 `json:"is_delivery"`
	Remark     string               `json:"remark"`
}

func (c CreateOrderReq) ToEntity() *e.Order {
	items := make([]e.OrderItem, len(c.OrderItems))
	for i, item := range c.OrderItems {
		items[i] = item.ToEntity()
	}

	return &e.Order{
		Address:    c.Address.ToEntity(),
		Items:      items,
		TipCents:   c.TipCents,
		IsDelivery: c.IsDelivery,
		Remark:     c.Remark,
	}
}

type UpdateOrderReq struct {
	OrderID int              `json:"order_id" binding:"required"`
	Status  int              `json:"status" binding:"required"`
	Address CreateAddressReq `json:"address" binding:"required"`
}

type GetOrderByIDReq struct {
	OrderID uint `json:"order_id" binding:"required"`
}

type OrderAddressRes struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

type OrderItemRes struct {
	ID                   int                       `json:"id"`
	ProductID            int                       `json:"product_id"`
	VariantID            int                       `json:"variant_id"`
	ItemCode             string                    `json:"item_code"`
	ProductName          string                    `json:"product_name"`
	VariantName          string                    `json:"variant_name"`
	TranslationsSnapshot e.TranslationsMap         `json:"translations_snapshot,omitempty"`
	SelectedModifiers    []e.OrderModifierSnapshot `json:"selected_modifiers"`
	SpecialInstructions  string                    `json:"special_instructions"`
	StockDeductedQty     int                       `json:"stock_deducted_qty"`
	BasePriceCents       int64                     `json:"base_price_cents"`
	ModifiersPriceCents  int64                     `json:"modifiers_price_cents"`
	UnitPriceCents       int64                     `json:"unit_price_cents"`
	Quantity             int                       `json:"quantity"`
	SubtotalCents        int64                     `json:"subtotal_cents"`
}

type OrderRes struct {
	ID               int             `json:"id"`
	OrderNumber      string          `json:"order_number"`
	BuyerID          int             `json:"buyer_id"`
	Address          OrderAddressRes `json:"address"`
	SubtotalCents    int64           `json:"subtotal_cents"`
	TaxCents         int64           `json:"tax_cents"`
	DeliveryFeeCents int64           `json:"delivery_fee_cents"`
	TipCents         int64           `json:"tip_cents"`
	TotalCents       int64           `json:"total_cents"`
	Status           int             `json:"status"`
	Remark           string          `json:"remark"`
	Items            []OrderItemRes  `json:"items"`
	CreatedAt        time.Time       `json:"created_at"`
}

func ToOrderRes(order *e.Order) OrderRes {
	items := make([]OrderItemRes, 0, len(order.Items))
	for _, item := range order.Items {
		mods := item.SelectedModifiers
		if mods == nil {
			mods = []e.OrderModifierSnapshot{}
		}
		items = append(items, OrderItemRes{
			ID:                   item.ID,
			ProductID:            item.ProductID,
			VariantID:            item.VariantID,
			ItemCode:             item.ItemCode,
			ProductName:          item.ProductName,
			VariantName:          item.VariantName,
			TranslationsSnapshot: item.TranslationsSnapshot,
			SelectedModifiers:    mods,
			SpecialInstructions:  item.SpecialInstructions,
			StockDeductedQty:     item.StockDeductedQty,
			BasePriceCents:       item.BasePriceCents,
			ModifiersPriceCents:  item.ModifiersPriceCents,
			UnitPriceCents:       item.UnitPriceCents,
			Quantity:             item.Quantity,
			SubtotalCents:        item.SubtotalCents,
		})
	}
	return OrderRes{
		ID:               order.ID,
		OrderNumber:      order.OrderNumber,
		BuyerID:          order.BuyerID,
		Address:          OrderAddressRes{Name: order.Address.Name, Phone: order.Address.Phone, Address: order.Address.Address},
		SubtotalCents:    order.SubtotalCents,
		TaxCents:         order.TaxCents,
		DeliveryFeeCents: order.DeliveryFeeCents,
		TipCents:         order.TipCents,
		TotalCents:       order.TotalCents,
		Status:           int(order.Status),
		Remark:           order.Remark,
		Items:            items,
		CreatedAt:        order.CreatedAt,
	}
}
