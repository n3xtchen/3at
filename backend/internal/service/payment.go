package service

import (
	"context"
	"errors"
	"log"
	"sort"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

const defaultCompensationTimeout = 10 * time.Second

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

var errPaymentIntentAttached = errors.New("payment intent attached concurrently")

type paymentStore interface {
	CreateOrder(ctx context.Context, order *e.Order, pricing OrderPricingConfig, now time.Time) error
	SavePaymentIntentID(ctx context.Context, orderID int, paymentIntentID string) error
	FindOrderForCancel(ctx context.Context, orderID int) (*m.Order, error)
	CancelUnpaidOrder(ctx context.Context, buyerID, orderID int, requireBuyer bool, requireEmptyPI bool) (string, error)
}

type gormPaymentStore struct {
	db *gorm.DB
}

func (s *gormPaymentStore) CreateOrder(ctx context.Context, order *e.Order, pricing OrderPricingConfig, now time.Time) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := createOrderTx(tx, order, pricing, now); err != nil {
			return err
		}
		if order.TotalCents <= 0 {
			return ErrInvalidOrder
		}
		return nil
	})
}

func (s *gormPaymentStore) SavePaymentIntentID(ctx context.Context, orderID int, paymentIntentID string) error {
	res := s.db.WithContext(ctx).Model(&m.Order{}).
		Where("id = ? AND status = ?", orderID, uint(e.OrderStatusUnpaid)).
		Update("payment_intent_id", paymentIntentID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrOrderStateInvalid
	}
	return nil
}

func (s *gormPaymentStore) FindOrderForCancel(ctx context.Context, orderID int) (*m.Order, error) {
	var orderModel m.Order
	if err := s.db.WithContext(ctx).First(&orderModel, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &orderModel, nil
}

func (s *gormPaymentStore) CancelUnpaidOrder(ctx context.Context, buyerID, orderID int, requireBuyer bool, requireEmptyPI bool) (string, error) {
	var attachedPI string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var orderModel m.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Items").
			First(&orderModel, orderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if !requireBuyer {
					return nil
				}
				return ErrOrderNotFound
			}
			return err
		}

		if requireBuyer && int(orderModel.BuyerID) != buyerID {
			return ErrOrderNotFound
		}

		switch e.OrderStatus(orderModel.Status) {
		case e.OrderStatusCancelled:
			return nil
		case e.OrderStatusUnpaid:
			if requireEmptyPI && orderModel.PaymentIntentID != nil && *orderModel.PaymentIntentID != "" {
				attachedPI = *orderModel.PaymentIntentID
				return errPaymentIntentAttached
			}
			return cancelOrderTx(tx, &orderModel)
		default:
			if !requireBuyer {
				return nil
			}
			return ErrOrderStateInvalid
		}
	})
	return attachedPI, err
}

type PaymentServiceImp struct {
	db       *gorm.DB
	store    paymentStore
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
		store:    &gormPaymentStore{db: db},
		gateway:  gateway,
		currency: currency,
		pricing:  pricing,
		nowFunc:  time.Now,
	}
}

func (s *PaymentServiceImp) getStore() paymentStore {
	if s.store != nil {
		return s.store
	}
	return &gormPaymentStore{db: s.db}
}

func (s *PaymentServiceImp) compensateCancelOrder(ctx context.Context, orderID int) {
	compCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultCompensationTimeout)
	defer cancel()

	if _, err := s.getStore().CancelUnpaidOrder(compCtx, 0, orderID, false, false); err != nil {
		log.Printf("[payment] failed to compensate cancel order_id=%d: %v", orderID, err)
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
	store := s.getStore()

	// 阶段 1（DB 事务）：完成校验、限量库存扣减与 UNPAID 订单落库，立即提交释放行锁。
	if err := store.CreateOrder(ctx, order, s.pricing, nowFn()); err != nil {
		return nil, err
	}

	// 阶段 2（事务外）：调用支付网关创建 PaymentIntent，避免持 DB 锁等待外部网络 I/O。
	pi, err := s.gateway.CreatePaymentIntent(ctx, order.TotalCents, s.currency, order.ID, order.OrderNumber)
	if err != nil {
		// 失败补偿：在独立事务中取消 UNPAID 订单并回补限量库存。
		s.compensateCancelOrder(ctx, order.ID)
		return nil, err
	}

	// 阶段 3（DB 更新）：将 PaymentIntent ID 回写至订单。
	if err := store.SavePaymentIntentID(ctx, order.ID, pi.ID); err != nil {
		// 失败补偿：先尝试取消远端 PaymentIntent，再取消本地订单并回补库存，避免孤儿 PaymentIntent 与库存泄漏。
		compCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultCompensationTimeout)
		defer cancel()
		if cancelErr := s.gateway.CancelPaymentIntent(compCtx, pi.ID); cancelErr != nil {
			log.Printf("[payment] failed to compensate cancel payment_intent=%s order_id=%d: %v", pi.ID, order.ID, cancelErr)
		}
		s.compensateCancelOrder(ctx, order.ID)
		return nil, err
	}

	order.PaymentIntentID = pi.ID
	return &CreatePaymentResult{
		OrderID:      order.ID,
		OrderNumber:  order.OrderNumber,
		TotalCents:   order.TotalCents,
		ClientSecret: pi.ClientSecret,
	}, nil
}

func (s *PaymentServiceImp) CancelOrderPayment(ctx context.Context, buyerID, orderID int) error {
	if buyerID <= 0 || orderID <= 0 {
		return ErrOrderNotFound
	}

	store := s.getStore()

	// 阶段 1（事务外只读预检）：检查订单归属与状态，已取消直接幂等返回。
	orderModel, err := store.FindOrderForCancel(ctx, orderID)
	if err != nil {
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

	// 阶段 2（事务外）：调用支付网关取消 PaymentIntent（兼容 Stripe 返回“已取消”的幂等情况）。
	gatewayConfigured := s.gateway != nil && s.gateway.IsConfigured()
	hasPI := orderModel.PaymentIntentID != nil && *orderModel.PaymentIntentID != ""
	if hasPI && gatewayConfigured {
		if err := s.gateway.CancelPaymentIntent(ctx, *orderModel.PaymentIntentID); err != nil {
			return err
		}
	}

	// 阶段 3（短事务）：加行锁复核订单归属与状态，执行 cancelOrderTx 回补限量库存；
	// 若加锁后发现并发 CreatePaymentIntent 刚回写了 payment_intent_id，先在事务外补取消该 PI 再重试短事务。
	attachedPI, err := store.CancelUnpaidOrder(ctx, buyerID, orderID, true, !hasPI && gatewayConfigured)
	if errors.Is(err, errPaymentIntentAttached) {
		if attachedPI != "" && gatewayConfigured {
			if cancelErr := s.gateway.CancelPaymentIntent(ctx, attachedPI); cancelErr != nil {
				return cancelErr
			}
		}
		_, err = store.CancelUnpaidOrder(ctx, buyerID, orderID, true, false)
	}
	return err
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
