package entity

import "time"

// LocaleText 单语言的展示文案
type LocaleText struct {
	Name        string `json:"name,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// TranslationsMap 多语言映射，key 为 ISO 639-1 语言码（如 "zh", "es"）
type TranslationsMap map[string]LocaleText

// ScheduleRule 时段规则
type ScheduleRule struct {
	Days  []int  `json:"days"`  // ISO 8601：1=Mon ... 7=Sun
	Start string `json:"start"` // "11:00"，左闭
	End   string `json:"end"`   // "15:00"，右开
}

// StoreSchedule 门店级共享时段
type StoreSchedule struct {
	ScheduleKey string
	Timezone    string
	Rules       []ScheduleRule
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ModifierOption 修饰项选项
type ModifierOption struct {
	ID              int
	GroupID         int
	Code            string
	Name            string
	Translations    TranslationsMap
	ExtraPriceCents int64
	IsAvailable     bool
	SortOrder       int
}

// ModifierGroup 修饰组
type ModifierGroup struct {
	ID           int
	Code         string
	Title        string
	Translations TranslationsMap
	MinSelect    int
	MaxSelect    int
	SortOrder    int
	Options      []ModifierOption
}

// SelectionType 由 Min/MaxSelect 推导，不落库
func (g ModifierGroup) SelectionType() string {
	switch {
	case g.MaxSelect > 1:
		return "MULTI"
	case g.MinSelect >= 1:
		return "SINGLE_REQUIRED"
	default:
		return "SINGLE_OPTIONAL"
	}
}

// ProductVariant 商品规格 (SKU)
type ProductVariant struct {
	ID                int
	ProductID         int
	SKUCode           string
	Name              string
	Description       string
	Translations      TranslationsMap
	PriceCents        int64
	Stock             *int // nil=不限库存，>=0=营销限量
	IsDefault         bool
	IsAvailable       bool
	ScheduleKey       *string
	SortOrder         int
	ModifierGroups    []ModifierGroup
	Product           *Product // 反向引用，供购物车等场景使用
	IsOrderable       bool     // 运行时动态计算，不落库
	UnavailableReason string   // 运行时动态计算，不落库
}

// CartModifierSelection 购物车只存 ID 引用
type CartModifierSelection struct {
	GroupID  uint `json:"group_id"`
	OptionID uint `json:"option_id"`
}

// OrderModifierSnapshot 订单项冻结的修饰项快照
type OrderModifierSnapshot struct {
	GroupID         uint            `json:"group_id"`
	GroupCode       string          `json:"group_code"`
	GroupTitle      string          `json:"group_title"`
	OptionID        uint            `json:"option_id"`
	OptionName      string          `json:"option_name"`
	Translations    TranslationsMap `json:"translations,omitempty"`
	ExtraPriceCents int64           `json:"extra_price_cents"`
}
