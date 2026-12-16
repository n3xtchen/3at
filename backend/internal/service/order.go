package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
	m "github.com/n3xtchen/gin-3at/internal/model"
)

const (
	// DefaultMinDeliverySubtotalCents 外送起送价（税前商品小计 $15.00）
	DefaultMinDeliverySubtotalCents int64 = 1500
	// DefaultNJSalesTaxRate 新泽西州消费税率（6.625%）
	DefaultNJSalesTaxRate float64 = 0.06625
)

type OrderPricingConfig struct {
	TaxRate                 float64 // 如 NJ 销售税 0.06625，默认 0
	DeliveryFeeCents        int64   // 外送配送费（美分），默认 0
	MinDeliverySubtotalCent int64   // 外送起送价（美分），默认 0（显式配置）
	TaxIncludesDeliveryFee  bool    // 税基是否包含配送费，默认 false
	Env                     string  // 运行环境（如 production），用于严格校验门店营业时段
}

type OrderQuoteResult struct {
	ServiceType                  string
	IsDelivery                   bool
	FulfillmentMode              string
	ScheduledAt                  *time.Time
	SubtotalCents                int64
	TaxCents                     int64
	DeliveryFeeCents             int64
	TipCents                     int64
	TotalCents                   int64
	MinDeliverySubtotalCents     int64
	MeetsDeliveryMinimum         bool
	AmountToDeliveryMinimumCents int64
}

type OrderService interface {
	CreateOrder(order *e.Order) error
	QuoteOrder(order *e.Order) (*OrderQuoteResult, error)
	GetOrderDetail(orderID int) (*e.Order, error)
	ListOrdersByBuyerID(buyerID int) ([]*e.Order, error)
}

type OrderServiceImp struct {
	db        *gorm.DB
	OrderRepo repo.OrderRepository
	Pricing   OrderPricingConfig
	NowFunc   func() time.Time
}

func NewOrderService(db *gorm.DB, orderRepo repo.OrderRepository) OrderService {
	return NewOrderServiceWithPricing(db, orderRepo, OrderPricingConfig{
		MinDeliverySubtotalCent: DefaultMinDeliverySubtotalCents,
	})
}

func NewOrderServiceWithPricing(db *gorm.DB, orderRepo repo.OrderRepository, pricing OrderPricingConfig) OrderService {
	if pricing.MinDeliverySubtotalCent < 0 {
		pricing.MinDeliverySubtotalCent = 0
	}
	if pricing.DeliveryFeeCents < 0 {
		pricing.DeliveryFeeCents = 0
	}
	if pricing.TaxRate < 0 {
		pricing.TaxRate = 0
	}
	return &OrderServiceImp{
		db:        db,
		OrderRepo: orderRepo,
		Pricing:   pricing,
		NowFunc:   time.Now,
	}
}

// CreateOrder 严格按第 6.3 节在事务内完成校验、限量库存扣减、美分算价与快照写入。
func (s *OrderServiceImp) CreateOrder(order *e.Order) error {
	nowFn := s.NowFunc
	if nowFn == nil {
		nowFn = time.Now
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		return createOrderTx(tx, order, s.Pricing, nowFn())
	})
}

func createOrderTx(tx *gorm.DB, order *e.Order, pricing OrderPricingConfig, now time.Time) error {
	if order == nil || order.BuyerID <= 0 || len(order.Items) == 0 {
		return ErrInvalidOrder
	}
	if order.TipCents < 0 {
		return ErrInvalidOrder
	}

	serviceType, isDelivery := NormalizeServiceType(order.ServiceType, order.IsDelivery)
	order.ServiceType = serviceType
	order.IsDelivery = isDelivery

	if strings.TrimSpace(order.Address.Name) == "" {
		return ErrInvalidOrder
	}
	normalizedPhone, err := NormalizeUSPhone(order.Address.Phone)
	if err != nil {
		return err
	}
	order.Address.Name = strings.TrimSpace(order.Address.Name)
	order.Address.Phone = normalizedPhone
	order.Address.Address = strings.TrimSpace(order.Address.Address)
	if isDelivery && order.Address.Address == "" {
		return ErrDeliveryAddressRequired
	}

	fulfillmentMode := strings.ToLower(strings.TrimSpace(order.FulfillmentMode))
	if fulfillmentMode != "schedule" {
		fulfillmentMode = "asap"
	}

	// 收集所有涉及的 variant_id 并按升序排列，避免并发死锁。
	qtyByVariant := make(map[int]int, len(order.Items))
	for _, item := range order.Items {
		if item.VariantID <= 0 || item.Quantity <= 0 {
			return ErrInvalidOrder
		}
		qtyByVariant[item.VariantID] += item.Quantity
	}

	variantIDs := make([]int, 0, len(qtyByVariant))
	for vid := range qtyByVariant {
		variantIDs = append(variantIDs, vid)
	}
	sort.Ints(variantIDs)

	// 加载门店时段表
	var scheduleModels []m.StoreSchedule
	if err := tx.Find(&scheduleModels).Error; err != nil {
		return err
	}
	schedules := make(map[string]e.StoreSchedule, len(scheduleModels))
	for _, sm := range scheduleModels {
		schedules[sm.ScheduleKey] = sm.ToEntity()
	}

	// 预约模式强制校验 scheduled_at（必填、未来 15 分钟至 7 天内且在营业时段内）；
	// 即时模式（asap）强制校验门店当前是否在营业时间内。
	if fulfillmentMode == "schedule" {
		if err := ValidateScheduledAtWithEnv(now, order.ScheduledAt, order.RawScheduledAt, schedules, pricing.Env); err != nil {
			return err
		}
	} else {
		if err := ValidateStoreOpenForASAPWithEnv(now, schedules, pricing.Env); err != nil {
			return err
		}
	}

	// 1 & 3a: 按 variant_id 升序 SELECT ... FOR UPDATE 锁定规格行，并加载商品与修饰组
	lockedVariants := make(map[int]m.ProductVariant, len(variantIDs))
	productsByID := make(map[uint]m.Product, len(variantIDs))
	for _, vid := range variantIDs {
		var variant m.ProductVariant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&variant, vid).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrVariantNotFound
			}
			return err
		}
		var product m.Product
		if err := tx.First(&product, variant.ProductID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductNotFound
			}
			return err
		}

		// 校验商品与规格可售开关
		if !product.IsAvailable || !variant.IsAvailable {
			return ErrProductUnavailable
		}
		// 校验时段窗口（asap 按当前时间，schedule 严格按合法 scheduled_at 校验）
		if !IsOrderAllowedInSchedule(now, fulfillmentMode, order.ScheduledAt, variant.ScheduleKey, schedules) {
			return ErrOutsideSchedule
		}
		// 校验限量库存
		if variant.Stock != nil && *variant.Stock < qtyByVariant[vid] {
			return ErrInsufficientStock
		}

		lockedVariants[vid] = variant
		productsByID[product.ID] = product
	}

	// 批量加载所涉规格绑定的修饰组与选项
	uintVariantIDs := make([]uint, 0, len(variantIDs))
	for _, vid := range variantIDs {
		uintVariantIDs = append(uintVariantIDs, uint(vid))
	}
	groupsByVariant, err := loadModifierGroupsTx(tx, uintVariantIDs)
	if err != nil {
		return err
	}

	// 2 & 4: 逐行校验修饰项、算价并构造待写入的快照行
	type preparedOrderLine struct {
		model       m.OrderItem
		optionsHash string
	}
	preparedLines := make([]preparedOrderLine, 0, len(order.Items))
	var subtotalCents int64

	for _, reqItem := range order.Items {
		variant := lockedVariants[reqItem.VariantID]
		product := productsByID[variant.ProductID]
		groups := groupsByVariant[variant.ID]

		snapshots, canonicalMods, modifiersPriceCents, err := ValidateAndResolveModifiers(groups, reqItem.RequestModifiers)
		if err != nil {
			return err
		}

		optionsHash, _, normalizedNote := ComputeOptionsHash(canonicalMods, reqItem.SpecialInstructions)

		basePriceCents := variant.PriceCents
		unitPriceCents := basePriceCents + modifiersPriceCents
		lineSubtotalCents := unitPriceCents * int64(reqItem.Quantity)
		subtotalCents += lineSubtotalCents

		stockDeductedQty := 0
		if variant.Stock != nil {
			stockDeductedQty = reqItem.Quantity
		}

		preparedLines = append(preparedLines, preparedOrderLine{
			model: m.OrderItem{
				ProductID:            product.ID,
				VariantID:            variant.ID,
				ItemCode:             product.ItemCode,
				ProductName:          product.Name,
				VariantName:          variant.Name,
				TranslationsSnapshot: product.Translations,
				SelectedModifiers:    snapshots,
				SpecialInstructions:  normalizedNote,
				StockDeductedQty:     stockDeductedQty,
				BasePriceCents:       basePriceCents,
				ModifiersPriceCents:  modifiersPriceCents,
				UnitPriceCents:       unitPriceCents,
				Quantity:             reqItem.Quantity,
				SubtotalCents:        lineSubtotalCents,
			},
			optionsHash: optionsHash,
		})
	}

	// 5: 整单汇总与外送起送价校验
	var deliveryFeeCents int64
	if order.IsDelivery {
		minSubtotal := pricing.MinDeliverySubtotalCent
		if minSubtotal > 0 && subtotalCents < minSubtotal {
			return ErrMinimumOrderNotMet
		}
		deliveryFeeCents = pricing.DeliveryFeeCents
	}

	taxableBase := subtotalCents
	if pricing.TaxIncludesDeliveryFee {
		taxableBase += deliveryFeeCents
	}
	taxCents := CalculateTaxCents(taxableBase, pricing.TaxRate)
	tipCents := order.TipCents
	totalCents := subtotalCents + taxCents + deliveryFeeCents + tipCents

	// 创建地址与订单主表
	addressModel := m.FromEntityAddress(order.Address)
	addressModel.UserID = order.BuyerID
	if err := tx.Create(&addressModel).Error; err != nil {
		return err
	}

	orderModel := &m.Order{
		OrderNum:         fmt.Sprintf("%d-%d", now.UnixNano(), order.BuyerID),
		BuyerID:          uint(order.BuyerID),
		AddressID:        addressModel.ID,
		SubtotalCents:    subtotalCents,
		TaxCents:         taxCents,
		DeliveryFeeCents: deliveryFeeCents,
		TipCents:         tipCents,
		TotalCents:       totalCents,
		Status:           uint(e.OrderStatusUnpaid),
		ServiceType:      serviceType,
		FulfillmentMode:  fulfillmentMode,
		ScheduledAt:      order.ScheduledAt,
		Remark:           order.Remark,
	}
	if err := tx.Create(orderModel).Error; err != nil {
		return err
	}

	// 写入订单项快照
	createdItems := make([]e.OrderItem, 0, len(preparedLines))
	for i := range preparedLines {
		line := &preparedLines[i]
		line.model.OrderID = orderModel.ID
		if err := tx.Create(&line.model).Error; err != nil {
			return err
		}
		createdItems = append(createdItems, line.model.ToEntity())
	}

	// 3b: 按 variant_id 升序扣减限量库存（stock IS NULL 跳过）
	for _, vid := range variantIDs {
		variant := lockedVariants[vid]
		if variant.Stock == nil {
			continue
		}
		if err := tx.Model(&m.ProductVariant{}).
			Where("id = ?", variant.ID).
			Update("stock", gorm.Expr("stock - ?", qtyByVariant[vid])).Error; err != nil {
			return err
		}
	}

	// 扣减或硬删除对应的购物车行
	for _, line := range preparedLines {
		var cartItem m.CartItem
		err := tx.Where("user_id = ? AND variant_id = ? AND options_hash = ?", order.BuyerID, line.model.VariantID, line.optionsHash).
			First(&cartItem).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if cartItem.Quantity > line.model.Quantity {
			if err := tx.Model(&cartItem).Update("quantity", cartItem.Quantity-line.model.Quantity).Error; err != nil {
				return err
			}
			continue
		}
		if err := tx.Delete(&cartItem).Error; err != nil {
			return err
		}
	}

	order.ID = int(orderModel.ID)
	order.OrderNumber = orderModel.OrderNum
	order.AddressID = int(addressModel.ID)
	order.SubtotalCents = subtotalCents
	order.TaxCents = taxCents
	order.DeliveryFeeCents = deliveryFeeCents
	order.TipCents = tipCents
	order.TotalCents = totalCents
	order.Status = e.OrderStatusUnpaid
	order.ServiceType = serviceType
	order.IsDelivery = isDelivery
	order.FulfillmentMode = fulfillmentMode
	order.Items = createdItems
	order.CreatedAt = orderModel.CreatedAt
	return nil
}

// QuoteOrder 统一算价接口：与 CreateOrder 共用后端税率、配送费、起送价和修饰项加价口径，不落库不扣库存。
func (s *OrderServiceImp) QuoteOrder(order *e.Order) (*OrderQuoteResult, error) {
	if order == nil || len(order.Items) == 0 || order.TipCents < 0 {
		return nil, ErrInvalidOrder
	}

	serviceType, isDelivery := NormalizeServiceType(order.ServiceType, order.IsDelivery)
	fulfillmentMode := strings.ToLower(strings.TrimSpace(order.FulfillmentMode))
	if fulfillmentMode != "schedule" {
		fulfillmentMode = "asap"
	}

	variantIDSet := make(map[int]struct{}, len(order.Items))
	variantIDs := make([]int, 0, len(order.Items))
	for _, item := range order.Items {
		if item.VariantID <= 0 || item.Quantity <= 0 {
			return nil, ErrInvalidOrder
		}
		if _, exists := variantIDSet[item.VariantID]; !exists {
			variantIDSet[item.VariantID] = struct{}{}
			variantIDs = append(variantIDs, item.VariantID)
		}
	}
	sort.Ints(variantIDs)

	variantsByID := make(map[int]m.ProductVariant, len(variantIDs))
	uintVariantIDs := make([]uint, 0, len(variantIDs))
	for _, vid := range variantIDs {
		var variant m.ProductVariant
		if err := s.db.First(&variant, vid).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrVariantNotFound
			}
			return nil, err
		}
		variantsByID[vid] = variant
		uintVariantIDs = append(uintVariantIDs, variant.ID)
	}

	groupsByVariant, err := loadModifierGroupsTx(s.db, uintVariantIDs)
	if err != nil {
		return nil, err
	}

	var subtotalCents int64
	for _, reqItem := range order.Items {
		variant := variantsByID[reqItem.VariantID]
		groups := groupsByVariant[variant.ID]
		_, _, modifiersPriceCents, err := ValidateAndResolveModifiers(groups, reqItem.RequestModifiers)
		if err != nil {
			return nil, err
		}
		unitPriceCents := variant.PriceCents + modifiersPriceCents
		subtotalCents += unitPriceCents * int64(reqItem.Quantity)
	}

	minSubtotal := s.Pricing.MinDeliverySubtotalCent
	if minSubtotal < 0 {
		minSubtotal = 0
	}

	var deliveryFeeCents int64
	meetsDeliveryMinimum := true
	var amountToMin int64
	if isDelivery {
		deliveryFeeCents = s.Pricing.DeliveryFeeCents
		if subtotalCents < minSubtotal {
			meetsDeliveryMinimum = false
			amountToMin = minSubtotal - subtotalCents
		}
	}

	taxableBase := subtotalCents
	if s.Pricing.TaxIncludesDeliveryFee {
		taxableBase += deliveryFeeCents
	}
	taxCents := CalculateTaxCents(taxableBase, s.Pricing.TaxRate)
	tipCents := order.TipCents
	totalCents := subtotalCents + taxCents + deliveryFeeCents + tipCents

	return &OrderQuoteResult{
		ServiceType:                  serviceType,
		IsDelivery:                   isDelivery,
		FulfillmentMode:              fulfillmentMode,
		ScheduledAt:                  order.ScheduledAt,
		SubtotalCents:                subtotalCents,
		TaxCents:                     taxCents,
		DeliveryFeeCents:             deliveryFeeCents,
		TipCents:                     tipCents,
		TotalCents:                   totalCents,
		MinDeliverySubtotalCents:     minSubtotal,
		MeetsDeliveryMinimum:         meetsDeliveryMinimum,
		AmountToDeliveryMinimumCents: amountToMin,
	}, nil
}

func loadModifierGroupsTx(tx *gorm.DB, variantIDs []uint) (map[uint][]e.ModifierGroup, error) {
	res := make(map[uint][]e.ModifierGroup)
	if len(variantIDs) == 0 {
		return res, nil
	}
	var bindings []m.VariantModifierGroup
	if err := tx.Where("variant_id IN ?", variantIDs).
		Order("sort_order ASC, modifier_group_id ASC").
		Find(&bindings).Error; err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return res, nil
	}
	groupIDSet := make(map[uint]struct{}, len(bindings))
	groupIDs := make([]uint, 0, len(bindings))
	for _, b := range bindings {
		if _, ok := groupIDSet[b.ModifierGroupID]; !ok {
			groupIDSet[b.ModifierGroupID] = struct{}{}
			groupIDs = append(groupIDs, b.ModifierGroupID)
		}
	}
	var groups []m.ModifierGroup
	if err := tx.Preload("Options", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC, id ASC")
	}).Where("id IN ?", groupIDs).Find(&groups).Error; err != nil {
		return nil, err
	}
	groupMap := make(map[uint]e.ModifierGroup, len(groups))
	for _, g := range groups {
		groupMap[g.ID] = g.ToEntity()
	}
	for _, b := range bindings {
		if g, ok := groupMap[b.ModifierGroupID]; ok {
			g.SortOrder = b.SortOrder
			res[b.VariantID] = append(res[b.VariantID], g)
		}
	}
	return res, nil
}

func (s *OrderServiceImp) GetOrderDetail(orderID int) (*e.Order, error) {
	return s.OrderRepo.GetDetailByID(orderID)
}

func (s *OrderServiceImp) ListOrdersByBuyerID(buyerID int) ([]*e.Order, error) {
	return s.OrderRepo.ListByBuyerID(buyerID)
}
