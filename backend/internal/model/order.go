package model

import (
	"time"

	"gorm.io/gorm"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

type Order struct {
	gorm.Model
	OrderNum         string      // 订单号
	BuyerID          uint        `gorm:"not null"`
	User             User        `gorm:"foreignKey:BuyerID;references:ID"`
	AddressID        uint        `gorm:"not null"`
	Address          Address     `gorm:"foreignKey:AddressID;references:ID"`
	SubtotalCents    int64       `gorm:"not null;default:0;check:chk_orders_subtotal,subtotal_cents >= 0"`
	TaxCents         int64       `gorm:"not null;default:0;check:chk_orders_tax,tax_cents >= 0"`
	DeliveryFeeCents int64       `gorm:"not null;default:0;check:chk_orders_delivery_fee,delivery_fee_cents >= 0"`
	TipCents         int64       `gorm:"not null;default:0;check:chk_orders_tip,tip_cents >= 0"`
	TotalCents       int64       `gorm:"not null;default:0;check:chk_orders_total,total_cents >= 0"`
	Items            []OrderItem `gorm:"foreignKey:OrderID"`
	Status           uint        // 1 未支付  2 已支付  3 已取消
	ServiceType      string      `gorm:"type:varchar(20);not null;default:'pickup'"`
	FulfillmentMode  string      `gorm:"type:varchar(20);not null;default:'asap'"`
	ScheduledAt      *time.Time
	PaymentIntentID  *string     `gorm:"size:128;index"`
	Remark           string      // 备注
	PaidAt           *time.Time
	ShippedAt        *time.Time
	CompletedAt      *time.Time
	CanceledAt       *time.Time
}

func (m Order) ToEntity() e.Order {
	orderItems := make([]e.OrderItem, len(m.Items))
	for i, item := range m.Items {
		orderItems[i] = item.ToEntity()
	}
	var paymentIntentID string
	if m.PaymentIntentID != nil {
		paymentIntentID = *m.PaymentIntentID
	}
	serviceType := m.ServiceType
	if serviceType == "" {
		if m.DeliveryFeeCents > 0 {
			serviceType = "delivery"
		} else {
			serviceType = "pickup"
		}
	}
	return e.Order{
		ID:               int(m.ID),
		OrderNumber:      m.OrderNum,
		BuyerID:          int(m.BuyerID),
		AddressID:        int(m.AddressID),
		Address:          m.Address.ToEntity(),
		Items:            orderItems,
		SubtotalCents:    m.SubtotalCents,
		TaxCents:         m.TaxCents,
		DeliveryFeeCents: m.DeliveryFeeCents,
		TipCents:         m.TipCents,
		TotalCents:       m.TotalCents,
		ServiceType:      serviceType,
		IsDelivery:       serviceType == "delivery",
		Status:           e.OrderStatus(m.Status),
		FulfillmentMode:  m.FulfillmentMode,
		ScheduledAt:      m.ScheduledAt,
		PaymentIntentID:  paymentIntentID,
		Remark:           m.Remark,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
		PaidAt:           m.PaidAt,
		ShippedAt:        m.ShippedAt,
		CompletedAt:      m.CompletedAt,
		CanceledAt:       m.CanceledAt,
	}
}

func FromEntityOrder(entity *e.Order) *Order {
	var paymentIntentID *string
	if entity.PaymentIntentID != "" {
		id := entity.PaymentIntentID
		paymentIntentID = &id
	}
	serviceType := entity.ServiceType
	if serviceType == "" {
		if entity.IsDelivery {
			serviceType = "delivery"
		} else {
			serviceType = "pickup"
		}
	}
	return &Order{
		Model:            gorm.Model{ID: uint(entity.ID)},
		OrderNum:         entity.OrderNumber,
		BuyerID:          uint(entity.BuyerID),
		AddressID:        uint(entity.AddressID),
		SubtotalCents:    entity.SubtotalCents,
		TaxCents:         entity.TaxCents,
		DeliveryFeeCents: entity.DeliveryFeeCents,
		TipCents:         entity.TipCents,
		TotalCents:       entity.TotalCents,
		Status:           uint(entity.Status),
		ServiceType:      serviceType,
		FulfillmentMode:  entity.FulfillmentMode,
		ScheduledAt:      entity.ScheduledAt,
		PaymentIntentID:  paymentIntentID,
		Remark:           entity.Remark,
		PaidAt:           entity.PaidAt,
		ShippedAt:        entity.ShippedAt,
		CompletedAt:      entity.CompletedAt,
		CanceledAt:       entity.CanceledAt,
	}
}
