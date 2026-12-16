# 3AT Bistro 商品数据结构设计方案

本文档基于 3AT Bistro 菜单（126 道菜、16 个分类、5 种售卖形态）与 `3at` 后端模型（`internal/model`），设计覆盖商品目录（Catalog）、修饰项（Modifiers）、购物车（Cart）与订单快照（Order）的完整数据结构。

## 1. 核心设计决策

| 维度 | 选定方案 | 说明 |
| --- | --- | --- |
| 核心商品模型 | `Category` + `Product` (SPU) + `ProductVariant` (SKU) + `ModifierGroup` / `ModifierOption` | 单价菜品对应 1 个默认 Variant；尺寸（`Pt./Qt.`）、午晚市套餐（`Lunch/Dinner`）、House Special 4 档均抽象为 Variant |
| 修饰项挂载层级 | 仅 Variant 级单层绑定（`variant_modifier_groups`） | 原商品级通用选项（辣度、饺子做法、Happy Meal 加购、L1/L4 主肉二选一、C7 蛋白替换）在导入时展开挂载到该商品的每个 Variant 上，彻底消除双层绑定与重复挂载校验 |
| 套餐表达方式 | 第一期不建 `combo_components` 表，以 `menu_catalog.xlsx` 为唯一数据源 | 午晚套餐固定配餐（如晚市叉烧炒饭+春卷）通过 `dinner_side_fixed` 修饰组表达并随 `selected_modifiers` 冻结进订单；`min=1, max=1` 且仅 1 个有效选项时前端按只读固定项渲染并自动带入下单。后续如需后厨拆单或估清联动再扩展 |
| 多语言与菜品编号 | 英文为主字段 + `translations` JSON 扩展 + `item_code` | 默认字段存英文，中文、西语等存入 `translations` JSON；保留菜单原编号（`1`–`77`、`H1`–`H14`、`A1`–`A8`、`L1`–`L20`（实为 17 道，跳过 `L8`/`L16`/`L18`）、`C1`–`C7`） |
| 库存与时段控制 | Product / Variant 单一可售开关 `is_available` + Variant 级可空 `stock` + `store_schedules` 时段配置 | `is_available` 兼管上下架与手动估清（无需每日自动恢复）；`stock IS NULL` 表示不限库存，`stock >= 0` 表示营销限量扣减，订单项记录实扣数量用于取消回补；时段通过 `schedule_key` 统一引用 `store_schedules`（如 `lunch_window`） |
| 金额精度 | 全链路统一使用整数美分 `BIGINT` (`int64`) | 彻底避免浮点精度误差，直接对齐 Stripe API 最小货币单位 |
| 下游适配范围 | 同步重构 `cart_items`、`order_items`、`orders`，以及访客购物车合并与取消回补库存逻辑 | 购物车按 `(user_id, variant_id, options_hash)` 去重且硬删除；订单项冻结完整菜品、规格、修饰项与金额快照 |
| Schema 真源 | GORM 模型 + `AutoMigrate` | 统一由 `internal/model/migrate.go` 维护，供 `internal/seed/migrate.go`、`cmd/importmenu` 与 `internal/testutils` 复用；第 4 章 GORM 模型为唯一真源，第 3 章仅列出表级约束验收清单与业务约定 |

## 2. 实体关系图（ER Diagram）

```mermaid
erDiagram
    categories ||--o{ products : contains
    products ||--|{ product_variants : has
    store_schedules ||--o{ product_variants : schedule_key

    product_variants ||--o{ variant_modifier_groups : binds
    modifier_groups ||--o{ variant_modifier_groups : linked_to
    modifier_groups ||--|{ modifier_options : has

    product_variants ||--o{ cart_items : selected_in
    orders ||--|{ order_items : contains
    products ||--o{ order_items : snapshot_of
    product_variants ||--o{ order_items : variant_snapshot_of
```

## 3. 数据库约定与约束清单

数据库沿用现有项目的 MySQL 8.0+ 与 `utf8mb4` 字符集。表结构以第 4 章 GORM 模型为唯一真源（`AutoMigrate` 建表），本章仅定义跨表约束、JSON 结构与业务规则；实现后用 `SHOW CREATE TABLE` 对照下表验收。

- **不使用软删除**：商品目录表、`cart_items` 与 `order_items` 均不设 `deleted_at`（只保留 `created_at` / `updated_at`）。日常下架或手动估清统一使用 `is_available = 0`（分类用 `is_active = 0`），订单行不删除。
- **数据完整性兜底**：金额与数量字段统一加 `CHECK` 约束（MySQL 8.0.16+ 生效），防止负价、零数量等脏数据。

### 3.1 表与约束验收清单

| 表名 | 唯一键 / 关键索引 | CHECK 约束 | 外键 / 备注 |
| --- | --- | --- | --- |
| `categories` | `UNIQUE(slug)`、`INDEX(is_active, sort_order)` | — | 英文为主，多语言存 `translations` |
| `products` | `UNIQUE(item_code)`、`INDEX(category_id, is_available, sort_order)` | — | FK `category_id -> categories(id)`；`is_available` 兼管上下架与手动估清 |
| `product_variants` | `UNIQUE(sku_code)`、`INDEX(product_id, is_available, sort_order)` | `price_cents >= 0`、`stock IS NULL OR stock >= 0` | FK `product_id -> products(id)`；每商品恰有一个 `is_default = 1` 由导入巡检与后台写入保证 |
| `store_schedules` | `PK(schedule_key)` | — | 门店共享时段，如 `lunch_window` |
| `modifier_groups` | `UNIQUE(code)` | `min_select >= 0`、`max_select >= 1 AND max_select >= min_select` | — |
| `modifier_options` | `UNIQUE(code)`、`INDEX(group_id, sort_order)` | `extra_price_cents >= 0` | FK `group_id -> modifier_groups(id)` |
| `variant_modifier_groups` | `PK(variant_id, modifier_group_id)` | — | 含 `sort_order`；FK 指向 `product_variants` 与 `modifier_groups` |
| `cart_items` | `UNIQUE(user_id, variant_id, options_hash)` | `quantity > 0` | 硬删除；FK `variant_id -> product_variants(id)` |
| `order_items` | `INDEX(order_id)` | `base_price_cents >= 0 AND modifiers_price_cents >= 0 AND quantity > 0 AND stock_deducted_qty >= 0` | FK `order_id -> orders(id)`；冻结菜品/规格/修饰项/金额快照 |

### 3.2 多语言 JSON 约定

`translations` 字段统一采用语言码（ISO 639-1）为顶层 key 的 JSON 对象，按需包含该表拥有的文案字段：

```json
{
  "zh": {
    "name": "左宗雞",
    "description": "秘制甜辣鸡块，配白饭"
  },
  "es": {
    "name": "Pollo General Tso"
  }
}
```

### 3.3 时段规则约定（`store_schedules`）

规格仅通过 `schedule_key` 引用 `store_schedules`，不设规格级自定义 JSON。系统默认内置两个共享时段键：

- `store_hours`：门店营业时间（周二公休，周一/三–六 `11:00`–`22:00`，周日 `12:00`–`22:00`）。
- `lunch_window`：午市时段（工作日排除周二公休，周一/三/四/五 `11:00`–`15:00`）。

`store_schedules.rules` 示例（`lunch_window`）：

```json
[
  {
    "days": [1, 3, 4, 5],
    "start": "11:00",
    "end": "15:00"
  }
]
```

- **映射与兜底**：网站版 `available_window` 中 `ALL` → `schedule_key = NULL`（全天可售），`LUNCH_WEEKDAY` → `schedule_key = 'lunch_window'`。引用不存在的 `schedule_key` 视为配置错误，按不可售处理并告警。
- **星期编码**：`days` 采用 ISO 8601（1=周一 … 7=周日）。Go 的 `time.Weekday` 中 0=周日，换算为 `iso := int(t.Weekday()); if iso == 0 { iso = 7 }`。
- **区间语义**：左闭右开 `[start, end)`，按门店时区（`America/New_York`）的下单当前时刻判定。
- **节假日与临时停售**：第一期不做节假日规则，临时停售手动关闭 `is_available`。

### 3.4 修饰项与套餐约定

- **单层挂载**：所有修饰组统一通过 `variant_modifier_groups` 挂载在 Variant 级；原商品级通用选项（如辣度、饺子做法、Happy Meal 加购）在导入时展开到该商品的每个 Variant。需要停用某组时直接取消绑定即可，不设 `modifier_groups.is_active`。
- **选择类型推导**：不单独存储 `selection_type`，由 `min_select` / `max_select` 推导：`min=1, max=1` 为单选必选，`min=0, max=1` 为单选可选，`max>1` 为多选。特别约定：当某组满足 `min_select=1, max_select=1` 且仅包含 1 个有效选项时（如 `dinner_side_fixed`，对应网站版 xlsx 中的 `FIXED_INFO`），前端渲染为只读固定配餐说明并在加购/下单时自动带入该选项，使其随 `selected_modifiers` 一起冻结进订单快照。
- **选项加价全局共享**：同一选项在所有商品上加价一致。若未来出现差异化加价，再增量建覆盖表。
- **套餐不单建表**：第一期以 `menu_catalog.xlsx` 为唯一数据源，不建 `combo_components` 表。午市配餐通过 `lunch_side`、晚市固定配餐通过 `dinner_side_fixed`、双拼加购通过 `happy_meal_side` / `happy_meal_side_rice_only` 表达。若后续需要按单点菜品拆单或估清联动，再增量扩展。

### 3.5 订单主表金额与履约字段约定（`orders`）

同步将 `orders` 表的金额字段统一改为美分整数，以承载销售税、配送费与小费（币种固定为 USD，传 Stripe 时使用配置项 `STRIPE_CURRENCY`，默认 `"usd"`），并持久化履约方式与预约时间：

- `subtotal_cents BIGINT NOT NULL`（商品行小计总和）
- `tax_cents BIGINT NOT NULL DEFAULT 0`（销售税，美分，按配置 `TAX_RATE` 默认 `0.06625` 计算）
- `delivery_fee_cents BIGINT NOT NULL DEFAULT 0`（配送费，美分，外送时按 `DELIVERY_FEE_CENTS` 默认 `300` 计收，自提为 `0`）
- `tip_cents BIGINT NOT NULL DEFAULT 0`（顾客小费，美分）
- `total_cents BIGINT NOT NULL`（实付总额 = `subtotal + tax + delivery_fee + tip`，直接传给 Stripe `PaymentIntent`）
- `service_type VARCHAR(20) NOT NULL DEFAULT 'pickup'`（`pickup` / `delivery`）
- `fulfillment_mode VARCHAR(20) NOT NULL DEFAULT 'asap'`（`asap` / `schedule`）
- `scheduled_at DATETIME NULL`（预约履约时刻；`fulfillment_mode = 'schedule'` 时必填）

口径约定：外送起送价按 `subtotal_cents`（税前、不含配送费与小费，默认 `MIN_DELIVERY_SUBTOTAL_CENTS=1500`）判定。当前实现税基仅计商品小计 `subtotal_cents`，配送费与小费不计税。

## 4. Go GORM 模型定义

贴合 `backend/internal/model/` 现有风格，核心模型定义如下。GORM 模型是 schema 的唯一真源：生产初始化（`internal/seed/migrate.go`）、菜单导入（`cmd/importmenu`）与测试库（`internal/testutils` 的 `InitTestDB`）均统一调用 `internal/model/migrate.go` 中的 `AutoMigrate`。复合索引用 `index:<name>,priority:N`、CHECK 用 `check:` tag 声明，外键由 belongs-to 关联字段生成。实现后用 `SHOW CREATE TABLE` 对照第 3.1 节清单验收。

```go
package model

import (
    "database/sql/driver"
    "encoding/json"
    "errors"
    "time"
)

// LocaleText 单语言的展示文案
type LocaleText struct {
    Name        string `json:"name,omitempty"`
    Title       string `json:"title,omitempty"`
    Description string `json:"description,omitempty"`
}

// TranslationsMap 多语言映射，key 为 ISO 639-1 语言码（如 "zh", "es"）
type TranslationsMap map[string]LocaleText

func (t TranslationsMap) Value() (driver.Value, error) {
    if t == nil {
        return nil, nil
    }
    return json.Marshal(t)
}

func (t *TranslationsMap) Scan(value any) error {
    if value == nil {
        *t = nil
        return nil
    }
    b, err := jsonBytes(value)
    if err != nil {
        return err
    }
    return json.Unmarshal(b, t)
}

// jsonBytes 兼容驱动以 []byte 或 string 返回 JSON 列
// 也可直接改用 gorm.io/datatypes 的 JSONType[T]，省去手写 Scan/Value
func jsonBytes(value any) ([]byte, error) {
    switch v := value.(type) {
    case []byte:
        return v, nil
    case string:
        return []byte(v), nil
    default:
        return nil, errors.New("invalid json column type")
    }
}

type ScheduleRule struct {
    Days  []int  `json:"days"`  // ISO 8601：1=Mon ... 7=Sun（注意 time.Weekday 中 0=Sunday）
    Start string `json:"start"` // "11:00"，左闭
    End   string `json:"end"`   // "15:00"，右开
}

// StoreSchedule 门店级共享时段，按 schedule_key 引用
type StoreSchedule struct {
    ScheduleKey string         `gorm:"type:varchar(32);primaryKey"`
    Timezone    string         `gorm:"type:varchar(64);not null;default:'America/New_York'"`
    Rules       []ScheduleRule `gorm:"type:json;serializer:json;not null"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type Category struct {
    ID           uint            `gorm:"primaryKey"`
    Slug         string          `gorm:"type:varchar(64);not null;uniqueIndex"`
    Name         string          `gorm:"type:varchar(80);not null"`
    Description  string          `gorm:"type:varchar(255);not null;default:''"`
    Translations TranslationsMap `gorm:"type:json"`
    SectionGroup string          `gorm:"type:varchar(32);not null;default:''"`
    SortOrder    int             `gorm:"not null;default:0;index:idx_categories_sort,priority:2"`
    IsActive     bool            `gorm:"not null;default:true;index:idx_categories_sort,priority:1"`
    Products     []Product       `gorm:"foreignKey:CategoryID"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

type Product struct {
    ID           uint             `gorm:"primaryKey"`
    ItemCode     string           `gorm:"type:varchar(16);not null;uniqueIndex"`
    CategoryID   uint             `gorm:"not null;index:idx_products_category_sort,priority:1"`
    Category     Category         `gorm:"foreignKey:CategoryID"`
    Name         string           `gorm:"type:varchar(120);not null"`
    Description  string           `gorm:"type:varchar(500);not null;default:''"`
    Translations TranslationsMap  `gorm:"type:json"`
    ImageURL     string           `gorm:"type:varchar(255);not null;default:''"`
    IsFeatured   bool             `gorm:"not null;default:false"`
    Badge        string           `gorm:"type:varchar(40);not null;default:''"`
    IsUpsell     bool             `gorm:"not null;default:false"`
    IsSpicy      bool             `gorm:"not null;default:false"`
    IsAvailable  bool             `gorm:"not null;default:true;index:idx_products_category_sort,priority:2"` // 上下架与手动估清统一开关
    SortOrder    int              `gorm:"not null;default:0;index:idx_products_category_sort,priority:3"`
    Variants     []ProductVariant `gorm:"foreignKey:ProductID"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

type ProductVariant struct {
    ID             uint            `gorm:"primaryKey"`
    ProductID      uint            `gorm:"not null;index:idx_variants_product_sort,priority:1"`
    Product        *Product        `gorm:"foreignKey:ProductID"`
    SKUCode        string          `gorm:"type:varchar(32);not null;uniqueIndex"`
    Name           string          `gorm:"type:varchar(80);not null"`
    Description    string          `gorm:"type:varchar(255);not null;default:''"`
    Translations   TranslationsMap `gorm:"type:json"`
    PriceCents     int64           `gorm:"not null;check:chk_variants_price,price_cents >= 0"`
    Stock          *int            `gorm:"default:null;check:chk_variants_stock,stock IS NULL OR stock >= 0"` // NULL=不限库存，>=0=营销限量
    IsDefault      bool            `gorm:"not null;default:false"`
    IsAvailable    bool            `gorm:"not null;default:true;index:idx_variants_product_sort,priority:2"` // 规格级上下架与估清
    ScheduleKey    *string         `gorm:"type:varchar(32);default:null"`
    SortOrder      int             `gorm:"not null;default:0;index:idx_variants_product_sort,priority:3"`
    ModifierGroups []ModifierGroup `gorm:"many2many:variant_modifier_groups;joinForeignKey:VariantID;joinReferences:ModifierGroupID"`
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

type ModifierGroup struct {
    ID           uint             `gorm:"primaryKey"`
    Code         string           `gorm:"type:varchar(64);not null;uniqueIndex"`
    Title        string           `gorm:"type:varchar(80);not null"`
    Translations TranslationsMap  `gorm:"type:json"`
    MinSelect    int              `gorm:"not null;default:0;check:chk_modifier_groups_min,min_select >= 0"`
    MaxSelect    int              `gorm:"not null;default:1;check:chk_modifier_groups_max,max_select >= 1 AND max_select >= min_select"`
    Options      []ModifierOption `gorm:"foreignKey:GroupID"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

// SelectionType 由 Min/MaxSelect 推导，不落库
// 当 MinSelect==1 && MaxSelect==1 且有效选项数仅为 1 时，前端按只读固定项展示并自动带入下单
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

type ModifierOption struct {
    ID              uint            `gorm:"primaryKey"`
    GroupID         uint            `gorm:"not null;index:idx_modifier_options_group,priority:1"`
    Code            string          `gorm:"type:varchar(64);not null;uniqueIndex"`
    Name            string          `gorm:"type:varchar(80);not null"`
    Translations    TranslationsMap `gorm:"type:json"`
    ExtraPriceCents int64           `gorm:"not null;default:0;check:chk_modifier_options_price,extra_price_cents >= 0"`
    IsAvailable     bool            `gorm:"not null;default:true"`
    SortOrder       int             `gorm:"not null;default:0;index:idx_modifier_options_group,priority:2"`
    CreatedAt       time.Time
    UpdatedAt       time.Time
}

// VariantModifierGroup 规格级修饰组绑定（显式建模以承载 sort_order）
type VariantModifierGroup struct {
    VariantID       uint `gorm:"primaryKey"`
    ModifierGroupID uint `gorm:"primaryKey"`
    SortOrder       int  `gorm:"not null;default:0"`
}

// CartItem 购物车行硬删除
type CartItem struct {
    ID                  uint                    `gorm:"primaryKey"`
    UserID              uint                    `gorm:"not null;uniqueIndex:uk_cart_user_variant_opts,priority:1"`
    VariantID           uint                    `gorm:"not null;uniqueIndex:uk_cart_user_variant_opts,priority:2"`
    Variant             ProductVariant          `gorm:"foreignKey:VariantID"`
    OptionsHash         string                  `gorm:"type:char(64);not null;uniqueIndex:uk_cart_user_variant_opts,priority:3"`
    SelectedModifiers   []CartModifierSelection `gorm:"type:json;serializer:json;not null"`
    SpecialInstructions string                  `gorm:"type:varchar(255);not null;default:''"`
    Quantity            int                     `gorm:"not null;default:1;check:chk_cart_quantity,quantity > 0"`
    CreatedAt           time.Time
    UpdatedAt           time.Time
}

// OrderItem 订单项完整冻结下单快照，不删除
type OrderItem struct {
    ID                   uint                    `gorm:"primaryKey"`
    OrderID              uint                    `gorm:"not null;index:idx_order_items_order"`
    ProductID            uint                    `gorm:"not null"`
    VariantID            uint                    `gorm:"not null"`
    ItemCode             string                  `gorm:"type:varchar(16);not null"`
    ProductName          string                  `gorm:"type:varchar(120);not null"`
    VariantName          string                  `gorm:"type:varchar(80);not null"`
    TranslationsSnapshot TranslationsMap         `gorm:"type:json"`
    SelectedModifiers    []OrderModifierSnapshot `gorm:"type:json;serializer:json;not null"`
    SpecialInstructions  string                  `gorm:"type:varchar(255);not null;default:''"`
    StockDeductedQty     int                     `gorm:"not null;default:0;check:chk_order_items_stock_deducted,stock_deducted_qty >= 0"`
    BasePriceCents       int64                   `gorm:"not null;check:chk_order_items_base_price,base_price_cents >= 0"`
    ModifiersPriceCents  int64                   `gorm:"not null;default:0;check:chk_order_items_mod_price,modifiers_price_cents >= 0"`
    UnitPriceCents       int64                   `gorm:"not null"`
    Quantity             int                     `gorm:"not null;check:chk_order_items_qty,quantity > 0"`
    SubtotalCents        int64                   `gorm:"not null"`
    CreatedAt            time.Time
    UpdatedAt            time.Time
}
```

`CartItem` 与 `OrderItem` 中的修饰项 JSON 结构：

```go
// CartModifierSelection 购物车只存 ID 引用，结账时以数据库最新价格为准
type CartModifierSelection struct {
    GroupID  uint `json:"group_id"`
    OptionID uint `json:"option_id"`
}

// OrderModifierSnapshot 订单项完整冻结下单时刻的修饰项与加价
// 同时保留 ID，便于按选项统计销量；展示一律用快照文案
type OrderModifierSnapshot struct {
    GroupID         uint            `json:"group_id"`
    GroupCode       string          `json:"group_code"`
    GroupTitle      string          `json:"group_title"`
    OptionID        uint            `json:"option_id"`
    OptionName      string          `json:"option_name"`
    Translations    TranslationsMap `json:"translations,omitempty"`
    ExtraPriceCents int64           `json:"extra_price_cents"`
}
```

## 5. 菜单 5 种售卖形态的落库映射示例

所有修饰组均落库于 `variant_modifier_groups`（原商品级通用选项在导入时展开挂载至该商品的每个 Variant）：

| 菜单形态 | 代表菜品 | `product_variants` | 修饰项绑定（`variant_modifier_groups`） |
| --- | --- | --- | --- |
| `SINGLE` 单价 | `1` Roast Pork Egg Roll | 1 条：`Regular` (`1_std`, `195`) | 无 |
| `SINGLE` + 必选做法 | `14` Pork Dumplings (8) | 1 条：`Regular` (`14_std`, `775`) | `dumpling_style` (`Fried` / `Steamed`) |
| `SIZED` 双规格 | `7` Bar-B-Q Spare Ribs | 2 条：`Small (4)` (`7_sm`, `895`)、`Large (8)` (`7_lg`, `1395`) | 无 |
| `SIZED` + 辣度 | `62` Curry Chicken w. Onion | 2 条：`Pt.` (`62_sm`, `850`)、`Qt.` (`62_lg`, `1295`) | 各规格均挂 `spice_level` (`Mild` / `Regular` / `Spicy` / `Extra Spicy`) |
| `TIERED_MEAL` 4 档套餐 | `H1` Fried Half Chicken | 4 条：`Plain` (`H1_t1`, `750`)、`w. Fried Rice or French Fries` (`H1_t2`, `995`)、`w. Pork/Chicken Fried Rice or Plantain` (`H1_t3`, `1095`)、`w. Shrimp or Beef Fried Rice` (`H1_t4`, `1250`) | Tier 2 挂 `hs_tier2_side`，Tier 3 挂 `hs_tier3_side`，Tier 4 挂 `hs_tier4_side` |
| `COMBO_PLATTER` 午晚市套餐 | `L17` General Tso's Chicken | 2 条：`Lunch Platter` (`L17_lunch`, `895`, `schedule_key=lunch_window`)、`Dinner Platter` (`L17_dinner`, `1150`, 全天, `is_default=true`) | 两规格均挂 `spice_level`；`Lunch` 另挂 `lunch_side`（炒饭或 5 种汽水）；`Dinner` 另挂 `dinner_side_fixed`（只读固定：叉烧炒饭 + 春卷） |
| `COMBO_PLATTER` 特例 | `L20` Bar-B-Q Spare Ribs | 1 条：`Dinner Platter` (`L20_dinner`, `1295`, 无 Lunch, `is_default=true`) | `dinner_side_fixed` |
| `COMBO_PLATTER` 主肉二选一 | `L1` Chow Mein / `L4` Lo Mein | 2 条：`Lunch Platter` (`895`)、`Dinner Platter` (`1095`, `is_default=true`) | 两规格均挂 `l1_protein` / `l4_protein` (`min=1, max=1`)；并分别挂 `lunch_side` 与 `dinner_side_fixed` |
| `FIXED_COMBO` 固定双拼 | `A1` Fried Shrimp & Crab Stick | 1 条：`Combo` (`A1_combo`, `850`) | `happy_meal_side` (`Plain +0` / `w. Fried Rice +75` / `w. French Fries +75`) |
| `FIXED_COMBO` 已含薯条 | `A5` / `A6` (含 French Fries) | 1 条：`Combo` (`850`) | `happy_meal_side_rice_only` (`Plain (Includes Fries) +0` / `w. Fried Rice +75`) |

`C7`（Chicken & Shrimp Garlic Sauce w. Mixed Vegetable，规格 `Order` / `C7_std`）同时挂载 `c7_protein_sub`（`min=0, max=1`，默认鸡虾双拼，可选替换鸡/猪/牛）与 `spice_level`。

## 6. 核心查询与交易校验规则

### 6.1 菜单展示与动态可用性

查询商品详情时，后端返回每个规格及其 `variant.ModifierGroups`，并在响应 DTO 中基于门店时区（`America/New_York`）计算每个规格的实时状态字段：

- `is_orderable`: `product.is_available && variant.is_available && (variant.stock == nil || *variant.stock > 0) && inSchedule(now)`
- `unavailable_reason`: 如 `"SOLD_OUT"`（估清）/ `"OUT_OF_STOCK"`（限量售罄）/ `"LUNCH_ONLY"`，前端据此置灰 `Lunch` 选项并展示提示文案，而非直接隐藏导致顾客疑惑。

### 6.2 购物车去重哈希（`options_hash`）

将同一用户、同一规格、完全相同选项与备注的加购合并计数，不同规格或不同选项拆成独立购物车行：

1. 将用户提交的 `selected_modifiers` 按 `(group_id ASC, option_id ASC)` 排序并去重。
2. 对 `special_instructions` 做 `strings.TrimSpace` 与多空格压缩。
3. 序列化规范字符串 `"{g1:o1,g2:o2}|note={normalized_note}"`，计算 SHA-256 十六进制字符串写入 `options_hash`。

写入购物车时，`group_id` 以数据库中选项所属组为准，与提交值不一致时拒绝请求。命中已有行时累加 `quantity`，可用 `INSERT ... ON DUPLICATE KEY UPDATE quantity = quantity + VALUES(quantity)` 一步完成。

### 6.3 下单服务端权威校验与算价

创建订单时，后端忽略客户端传入的任何价格，严格按以下顺序在事务中执行：

1. **合法性与时段校验**：校验 `product.is_available` 与 `variant.is_available` 均为真；按 3.3 的时段规则校验当前时刻在允许窗口内。
2. **修饰项归属与数量校验**：加载该 `variant` 绑定的所有 `ModifierGroup`。校验提交的每个 `option_id` 属于合法组且 `is_available = true`，同一选项不得重复提交；校验每个组的选中数量满足 `min_select <= count <= max_select`。
3. **限量库存扣减**：按 `variant_id` 升序执行 `SELECT ... FOR UPDATE` 锁定规格行（沿用现有按 ID 排序加锁的做法避免死锁），再以锁定后的值判断：`stock IS NULL` 时跳过扣减并记 `stock_deducted_qty = 0`；`stock >= quantity` 时执行 `UPDATE product_variants SET stock = stock - ? WHERE id = ?` 并记 `stock_deducted_qty = quantity`；否则返回库存不足。
4. **权威算价与快照写入**：
    - `base_price_cents = variant.PriceCents`
    - `modifiers_price_cents = sum(option.ExtraPriceCents)`
    - `unit_price_cents = base_price_cents + modifiers_price_cents`
    - `subtotal_cents = unit_price_cents * quantity`
    - 冻结 `item_code`、`product_name`、`variant_name`、`translations_snapshot`、`selected_modifiers` 与 `stock_deducted_qty` 写入 `order_items`。
5. **整单汇总**：计算 `orders.subtotal_cents`、`tax_cents`（按配置税率对整单税基四舍五入到美分，不逐行舍入）、`delivery_fee_cents`、`tip_cents` 与 `total_cents`，按 3.5 口径校验外送起送价（默认 `$15.00` = `1500` 美分），向 Stripe 发起以 `total_cents` 为金额、币种为 `"usd"` 的支付意图。

### 6.4 取消订单与库存回补

支付失败、超时或主动取消时，按 `order_items.variant_id` 聚合 `stock_deducted_qty`，只对大于 0 的规格执行 `UPDATE product_variants SET stock = stock + ? WHERE id = ? AND stock IS NOT NULL`，同样按 `variant_id` 升序加锁。

- 下单时不限库存、之后改为限量：`stock_deducted_qty = 0`，不会凭空增加库存。
- 下单时限量、之后改为不限：`stock IS NOT NULL` 条件不满足，跳过回补。
- 修饰项不参与库存，无需回补。

### 6.5 访客购物车合并

访客登录或升级为正式账号时，按 `(variant_id, options_hash)` 将访客购物车行合并到目标用户：目标用户已有相同键的行时累加 `quantity` 并硬删除访客行，否则直接改写 `user_id`。限量规格按合并时的 `stock` 封顶，不限库存规格不封顶。

## 7. `3at` 仓库落地实现映射

本方案已在 `3at` 仓库全链路落地：

- **数据层 (`backend/internal/model/`)**：重构 `Category`、`Product`、`CartItem`、`OrderItem`、`Order`，新增 `ProductVariant`、`ModifierGroup`、`ModifierOption`、`VariantModifierGroup`、`StoreSchedule`，并通过 `backend/internal/model/migrate.go` 的 `AutoMigrate` 统一供 `internal/seed/migrate.go`、`cmd/importmenu` 与 `internal/testutils` 复用。`Favorite` 仍按 `product_id` 收藏整道菜，收藏列表 DTO 改取默认规格价格（`price_cents`）与 `default_variant_id`。
- **领域层 (`backend/internal/domain/entity/` & `repository/`)**：更新实体与仓储接口，支持按 `category_id` / `product_id` 预加载 Variants 与 ModifierGroups。
- **数据访问层 (`backend/internal/dao/`)**：`UserDao.MergeGuestToUser` 按 6.5 节的 `(variant_id, options_hash)` 合并访客购物车并按 `ProductVariant.Stock` 封顶；`CartDao` 按新唯一键读写并支持 `Clear`。
- **业务层 (`backend/internal/service/`)**：
    - `CartService`：基于 `variant_id` + `options_hash` 读写购物车，校验修饰项合法性与 `variant.Stock`（可空），支持按 `fulfillment_mode` / `scheduled_at` 计算时段可用性。
    - `OrderService`：实现门店营业与午市时段校验、修饰项校验、可空库存扣减并记录 `stock_deducted_qty`、美分算价与订单快照写入，同时提供 `Quote` 统一试算接口。
    - `PaymentService`：直接使用 `order.TotalCents` 对接 Stripe，移除原有的 `float64 * 100` 转换；`cancelOrderTx` 按 6.4 节根据 `variant_id` + `stock_deducted_qty` 回补库存。
    - `StoreService`：提供 `GET /api/v1/store/info`，返回门店配置、营业状态、`store_hours` 与 `lunch_window`。
- **接口与 DTO (`backend/internal/dto/` & `backend/internal/handler/`)**：升级商品列表/详情、购物车、收藏夹、试算、下单与支付请求响应体，直接透传 `translations`、`section_group`、`is_featured`、`badge`、`is_upsell` 等字段。
- **菜单导入与内置演示数据 (`backend/cmd/importmenu/`、`backend/internal/importer/` & `backend/internal/seed/`)**：
    - `cmd/importmenu` + `internal/importer` 实现 `menu_catalog.xlsx` 幂等导入与导入后巡检（支持 `--image-map` 与 `--reset`），按默认规格规则（`Combination Platters` 以 `Dinner Platter` 为默认，其余取 `sort_order = 1`）写入并校验 `schedule_key`。
    - `internal/seed` 提供 3AT Bistro 内置演示菜单与时段种子，便于 `make dev-seed` 开箱运行。

## 8. 修订记录

### v4（2026-12-16，代码落地同步）

对齐主分支单页菜单、履约链路与品牌统一（3AT Bistro）后的最新代码实现：

| 类别 | 变更内容 | 位置 |
| --- | --- | --- |
| 品牌与税率口径 | 品牌名统一为 `3AT Bistro`；税率与配送费改为引用可配置环境变量（默认 `TAX_RATE=0.06625`、`DELIVERY_FEE_CENTS=300`、`MIN_DELIVERY_SUBTOTAL_CENTS=1500`） | 1、3.5、6.3 |
| 菜单展示与履约字段 | `Category` 补充 `SectionGroup`；`Product` 补充 `IsFeatured`、`Badge`、`IsUpsell`；`Order` 补充 `ServiceType`、`FulfillmentMode`、`ScheduledAt` | 3.5、4、7 |
| 门店与午市时段 | 补充 `store_hours`（周二公休），`lunch_window` 同步为 `[1, 3, 4, 5]` | 3.3 |
| 迁移与导入入口 | 更新 `AutoMigrate` 真源为 `internal/model/migrate.go`，第 7 章更新为已落地映射（含 `cmd/importmenu` 与 `internal/seed`） | 1、4、7 |

### v3（2026-12-14，奥卡姆剃刀精简）

基于 `v2` 做最小必要化裁剪，**保留**营销限量库存链路（可空 `stock` + `FOR UPDATE` + `stock_deducted_qty` + 取消回补）：

| 类别 | 变更内容 | 位置 |
| --- | --- | --- |
| 修饰组单层化 | 删除 `product_modifier_groups` 与跨表挂载不变量，统一落库 `variant_modifier_groups`（导入时展开） | 1、2、3.4、4、5、6.1、6.3、7 |
| 去掉软删除 | 目录表与 `order_items` 均移除 `deleted_at` 及编码改写约定 | 3、4 |
| 合并可售开关 | 估清改由人工手动管理，Product / Variant 合并 `is_active` 与 `is_available` 为单一 `is_available` | 1、3.1、4、6.1、6.3 |
| 精简时段与约束 | 移除 `availability_schedule` JSON 与默认规格生成列 `default_flag_key`，统一使用 `schedule_key` 与导入巡检 | 1、3.1、3.3、4、6.1、7 |
| 清理冗余字段 | 移除 `discount_cents`、`currency`、`cart_items.product_id`、`modifier_groups.is_active`、`modifier_options.is_default` | 3.1、3.4、3.5、4、6.2、6.3 |
| 消除重复表述 | ER 图仅保留关系；第 3 章缩为约束验收清单，第 4 章补全 `OrderItem` / `VariantModifierGroup` 成为唯一真源；清理未定义的 `store_config` 引用及过时修订表 | 2、3、4、7、8 |
