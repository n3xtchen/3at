package entity

import (
	"time"
)

type OrderStatus int

// 支付状态枚举
const (
	OrderStatusUnpaid    OrderStatus = 1 // 未支付
	OrderStatusPaid      OrderStatus = 2 // 已支付
	OrderStatusCancelled OrderStatus = 3 // 已取消
	OrderStatusRefunded  OrderStatus = 4 // 已退款
	OrderStatusCompleted OrderStatus = 5 // 已完成
)

type Order struct {
	ID               int         // 业务唯一标识
	OrderNumber      string      // 订单编号
	BuyerID          int         // 买家ID
	Items            []OrderItem // 订单项
	AddressID        int         // 收货地址ID
	Address          Address     // 收货地址
	SubtotalCents    int64       // 商品行小计总和（美分）
	TaxCents         int64       // 销售税（美分）
	DeliveryFeeCents int64       // 配送费（美分）
	TipCents         int64       // 顾客小费（美分）
	TotalCents       int64       // 实付总额（美分）
	ServiceType      string      // 履约方式: pickup | delivery
	IsDelivery       bool        // 是否外送（与 ServiceType == "delivery" 同步）
	FulfillmentMode  string      // 取餐时间维度: asap | schedule
	ScheduledAt      *time.Time  // 预约时间（schedule 模式下必填）
	RawScheduledAt   string      // 原始预约时间字符串（用于服务层校验非法格式）
	Status           OrderStatus // 订单状态
	PaymentIntentID  string      // Stripe PaymentIntent ID
	Remark           string      // 备注
	CreatedAt        time.Time
	UpdatedAt        time.Time
	PaidAt           *time.Time
	ShippedAt        *time.Time
	CompletedAt      *time.Time
	CanceledAt       *time.Time
}

type OrderItem struct {
	ID                   int
	OrderID              int
	ProductID            int
	VariantID            int
	ItemCode             string
	ProductName          string
	VariantName          string
	TranslationsSnapshot TranslationsMap
	SelectedModifiers    []OrderModifierSnapshot
	// RequestModifiers 下单请求传入的选项 ID，供服务端校验与冻结快照使用，不直接落库
	RequestModifiers    []CartModifierSelection
	SpecialInstructions string
	StockDeductedQty    int
	BasePriceCents      int64
	ModifiersPriceCents int64
	UnitPriceCents      int64
	Quantity            int
	SubtotalCents       int64
}
