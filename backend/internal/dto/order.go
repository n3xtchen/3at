package dto

import (
	"strings"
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
	Address         CreateAddressReq     `json:"address" binding:"required"`
	OrderItems      []CreateOrderItemReq `json:"order_items" binding:"required,min=1"`
	TipCents        int64                `json:"tip_cents"`
	ServiceType     string               `json:"service_type"`
	IsDelivery      bool                 `json:"is_delivery"`
	FulfillmentMode string               `json:"fulfillment_mode"`
	ScheduledAt     string               `json:"scheduled_at"`
	Remark          string               `json:"remark"`
}

func (c CreateOrderReq) ToEntity() *e.Order {
	items := make([]e.OrderItem, len(c.OrderItems))
	for i, item := range c.OrderItems {
		items[i] = item.ToEntity()
	}

	mode := strings.ToLower(strings.TrimSpace(c.FulfillmentMode))
	if mode != "schedule" {
		mode = "asap"
	}

	serviceType := strings.ToLower(strings.TrimSpace(c.ServiceType))
	isDelivery := c.IsDelivery
	switch serviceType {
	case "delivery":
		isDelivery = true
	case "pickup":
		isDelivery = false
	default:
		if isDelivery {
			serviceType = "delivery"
		} else {
			serviceType = "pickup"
		}
	}

	rawScheduledAt := strings.TrimSpace(c.ScheduledAt)
	var scheduledAt *time.Time
	if rawScheduledAt != "" {
		if parsed, err := time.Parse(time.RFC3339, rawScheduledAt); err == nil {
			scheduledAt = &parsed
		}
	}

	return &e.Order{
		Address:         c.Address.ToEntity(),
		Items:           items,
		TipCents:        c.TipCents,
		ServiceType:     serviceType,
		IsDelivery:      isDelivery,
		FulfillmentMode: mode,
		ScheduledAt:     scheduledAt,
		RawScheduledAt:  rawScheduledAt,
		Remark:          c.Remark,
	}
}

type OrderQuoteReq struct {
	OrderItems      []CreateOrderItemReq `json:"order_items" binding:"required,min=1"`
	TipCents        int64                `json:"tip_cents"`
	ServiceType     string               `json:"service_type"`
	IsDelivery      bool                 `json:"is_delivery"`
	FulfillmentMode string               `json:"fulfillment_mode"`
	ScheduledAt     string               `json:"scheduled_at"`
}

func (q OrderQuoteReq) ToEntity() *e.Order {
	items := make([]e.OrderItem, len(q.OrderItems))
	for i, item := range q.OrderItems {
		items[i] = item.ToEntity()
	}

	mode := strings.ToLower(strings.TrimSpace(q.FulfillmentMode))
	if mode != "schedule" {
		mode = "asap"
	}

	serviceType := strings.ToLower(strings.TrimSpace(q.ServiceType))
	isDelivery := q.IsDelivery
	switch serviceType {
	case "delivery":
		isDelivery = true
	case "pickup":
		isDelivery = false
	default:
		if isDelivery {
			serviceType = "delivery"
		} else {
			serviceType = "pickup"
		}
	}

	rawScheduledAt := strings.TrimSpace(q.ScheduledAt)
	var scheduledAt *time.Time
	if rawScheduledAt != "" {
		if parsed, err := time.Parse(time.RFC3339, rawScheduledAt); err == nil {
			scheduledAt = &parsed
		}
	}

	return &e.Order{
		Items:           items,
		TipCents:        q.TipCents,
		ServiceType:     serviceType,
		IsDelivery:      isDelivery,
		FulfillmentMode: mode,
		ScheduledAt:     scheduledAt,
		RawScheduledAt:  rawScheduledAt,
	}
}

type OrderQuoteRes struct {
	ServiceType                  string     `json:"service_type"`
	IsDelivery                   bool       `json:"is_delivery"`
	FulfillmentMode              string     `json:"fulfillment_mode"`
	ScheduledAt                  *time.Time `json:"scheduled_at,omitempty"`
	SubtotalCents                int64      `json:"subtotal_cents"`
	TaxCents                     int64      `json:"tax_cents"`
	DeliveryFeeCents             int64      `json:"delivery_fee_cents"`
	TipCents                     int64      `json:"tip_cents"`
	TotalCents                   int64      `json:"total_cents"`
	MinDeliverySubtotalCents     int64      `json:"min_delivery_subtotal_cents"`
	MeetsDeliveryMinimum         bool       `json:"meets_delivery_minimum"`
	AmountToDeliveryMinimumCents int64      `json:"amount_to_delivery_minimum_cents"`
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
	ServiceType      string          `json:"service_type"`
	IsDelivery       bool            `json:"is_delivery"`
	FulfillmentMode  string          `json:"fulfillment_mode,omitempty"`
	ScheduledAt      *time.Time      `json:"scheduled_at,omitempty"`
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
	serviceType := order.ServiceType
	if serviceType == "" {
		if order.IsDelivery || order.DeliveryFeeCents > 0 {
			serviceType = "delivery"
		} else {
			serviceType = "pickup"
		}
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
		ServiceType:      serviceType,
		IsDelivery:       serviceType == "delivery",
		FulfillmentMode:  order.FulfillmentMode,
		ScheduledAt:      order.ScheduledAt,
		Remark:           order.Remark,
		Items:            items,
		CreatedAt:        order.CreatedAt,
	}
}
