package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

type PaymentIntentResult struct {
	ID           string
	ClientSecret string
}

type WebhookEvent struct {
	Type            string
	PaymentIntentID string
}

type PaymentGateway interface {
	IsConfigured() bool
	CreatePaymentIntent(ctx context.Context, amountCents int64, currency string, orderID int, orderNumber string) (*PaymentIntentResult, error)
	CancelPaymentIntent(ctx context.Context, paymentIntentID string) error
	GetPaymentIntentStatus(ctx context.Context, paymentIntentID string) (string, error)
	ParseWebhookEvent(payload []byte, signature string) (*WebhookEvent, error)
}

type CreatePaymentResult struct {
	OrderID      int    `json:"order_id"`
	OrderNumber  string `json:"order_number"`
	TotalCents   int64  `json:"total_cents"`
	ClientSecret string `json:"client_secret"`
}

type PaymentService interface {
	CreatePaymentIntent(ctx context.Context, order *e.Order) (*CreatePaymentResult, error)
	CancelOrderPayment(ctx context.Context, buyerID, orderID int) error
	SyncOrderPayment(ctx context.Context, buyerID, orderID int) error
	HandleWebhook(ctx context.Context, payload []byte, signature string) error
}

type PaymentServiceImp struct {
	db       *gorm.DB
	gateway  PaymentGateway
	currency string
	pricing  OrderPricingConfig
	nowFunc  func() time.Time
}

func NewPaymentService(db *gorm.DB, gateway PaymentGateway, currency string) PaymentService {
	return NewPaymentServiceWithPricing(db, gateway, currency, OrderPricingConfig{
		MinDeliverySubtotalCent: DefaultMinDeliverySubtotalCents,
	})
}

func NewPaymentServiceWithPricing(db *gorm.DB, gateway PaymentGateway, currency string, pricing OrderPricingConfig) PaymentService {
	if currency == "" {
		currency = "usd"
	}
	if pricing.MinDeliverySubtotalCent < 0 {
		pricing.MinDeliverySubtotalCent = 0
	}
	if pricing.DeliveryFeeCents < 0 {
		pricing.DeliveryFeeCents = 0
	}
	if pricing.TaxRate < 0 {
		pricing.TaxRate = 0
	}
	return &PaymentServiceImp{
		db:       db,
		gateway:  gateway,
		currency: currency,
		pricing:  pricing,
		nowFunc:  time.Now,
	}
}

func (s *PaymentServiceImp) CreatePaymentIntent(ctx context.Context, order *e.Order) (*CreatePaymentResult, error) {
	if s.gateway == nil || !s.gateway.IsConfigured() {
		return nil, ErrPaymentNotConfigured
	}

	nowFn := s.nowFunc
	if nowFn == nil {
		nowFn = time.Now
	}

	var result *CreatePaymentResult
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := createOrderTx(tx, order, s.pricing, nowFn()); err != nil {
			return err
		}

		if order.TotalCents <= 0 {
			return ErrInvalidOrder
		}

		pi, err := s.gateway.CreatePaymentIntent(ctx, order.TotalCents, s.currency, order.ID, order.OrderNumber)
		if err != nil {
			return err
		}

		if err := tx.Model(&m.Order{}).
			Where("id = ?", order.ID).
			Update("payment_intent_id", pi.ID).Error; err != nil {
			return err
		}

		order.PaymentIntentID = pi.ID
		result = &CreatePaymentResult{
			OrderID:      order.ID,
			OrderNumber:  order.OrderNumber,
			TotalCents:   order.TotalCents,
			ClientSecret: pi.ClientSecret,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *PaymentServiceImp) CancelOrderPayment(ctx context.Context, buyerID, orderID int) error {
	if buyerID <= 0 || orderID <= 0 {
		return ErrOrderNotFound
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var orderModel m.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Items").
			First(&orderModel, orderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}

		if int(orderModel.BuyerID) != buyerID {
			return ErrOrderNotFound
		}

		switch e.OrderStatus(orderModel.Status) {
		case e.OrderStatusCancelled:
			return nil
		case e.OrderStatusUnpaid:
		default:
			return ErrOrderStateInvalid
		}

		if orderModel.PaymentIntentID != nil && *orderModel.PaymentIntentID != "" && s.gateway != nil && s.gateway.IsConfigured() {
			if err := s.gateway.CancelPaymentIntent(ctx, *orderModel.PaymentIntentID); err != nil {
				return err
			}
		}

		return cancelOrderTx(tx, &orderModel)
	})
}

func (s *PaymentServiceImp) SyncOrderPayment(ctx context.Context, buyerID, orderID int) error {
	if buyerID <= 0 || orderID <= 0 {
		return ErrOrderNotFound
	}

	var orderModel m.Order
	if err := s.db.WithContext(ctx).First(&orderModel, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOrderNotFound
		}
		return err
	}

	if int(orderModel.BuyerID) != buyerID {
		return ErrOrderNotFound
	}

	if e.OrderStatus(orderModel.Status) != e.OrderStatusUnpaid {
		return nil
	}

	if orderModel.PaymentIntentID == nil || *orderModel.PaymentIntentID == "" || s.gateway == nil || !s.gateway.IsConfigured() {
		return nil
	}

	status, err := s.gateway.GetPaymentIntentStatus(ctx, *orderModel.PaymentIntentID)
	if err != nil {
		return err
	}

	if status != "succeeded" && status != "canceled" {
		return nil
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var lockedOrder m.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Items").
			First(&lockedOrder, orderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}

		if int(lockedOrder.BuyerID) != buyerID {
			return ErrOrderNotFound
		}

		if e.OrderStatus(lockedOrder.Status) != e.OrderStatusUnpaid {
			return nil
		}

		switch status {
		case "succeeded":
			return markOrderPaidTx(tx, &lockedOrder)
		case "canceled":
			return cancelOrderTx(tx, &lockedOrder)
		default:
			return nil
		}
	})
}

func markOrderPaidTx(tx *gorm.DB, orderModel *m.Order) error {
	if e.OrderStatus(orderModel.Status) != e.OrderStatusUnpaid {
		return nil
	}
	now := time.Now()
	return tx.Model(orderModel).Updates(map[string]any{
		"status":  uint(e.OrderStatusPaid),
		"paid_at": &now,
	}).Error
}

func (s *PaymentServiceImp) HandleWebhook(ctx context.Context, payload []byte, signature string) error {
	if s.gateway == nil {
		return ErrPaymentNotConfigured
	}

	event, err := s.gateway.ParseWebhookEvent(payload, signature)
	if err != nil {
		return err
	}
	if event == nil || event.PaymentIntentID == "" {
		return nil
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var orderModel m.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Items").
			Where("payment_intent_id = ?", event.PaymentIntentID).
			First(&orderModel).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		switch event.Type {
		case "payment_intent.succeeded":
			return markOrderPaidTx(tx, &orderModel)

		case "payment_intent.canceled", "payment_intent.payment_failed":
			if e.OrderStatus(orderModel.Status) != e.OrderStatusUnpaid {
				return nil
			}
			return cancelOrderTx(tx, &orderModel)
		default:
			return nil
		}
	})
}

// cancelOrderTx 按第 6.4 节聚合 stock_deducted_qty 并按 variant_id 升序加锁回补限量库存。
func cancelOrderTx(tx *gorm.DB, orderModel *m.Order) error {
	restoreQty := make(map[uint]int, len(orderModel.Items))
	variantIDs := make([]int, 0, len(orderModel.Items))
	for _, item := range orderModel.Items {
		if item.StockDeductedQty <= 0 {
			continue
		}
		if _, exists := restoreQty[item.VariantID]; !exists {
			variantIDs = append(variantIDs, int(item.VariantID))
		}
		restoreQty[item.VariantID] += item.StockDeductedQty
	}
	sort.Ints(variantIDs)

	for _, vid := range variantIDs {
		qty := restoreQty[uint(vid)]
		if qty <= 0 {
			continue
		}
		var variant m.ProductVariant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&variant, vid).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return err
		}
		if variant.Stock == nil {
			continue
		}
		if err := tx.Model(&m.ProductVariant{}).
			Where("id = ? AND stock IS NOT NULL", vid).
			Update("stock", gorm.Expr("stock + ?", qty)).Error; err != nil {
			return err
		}
	}

	now := time.Now()
	return tx.Model(orderModel).Updates(map[string]any{
		"status":      uint(e.OrderStatusCancelled),
		"canceled_at": &now,
	}).Error
}
