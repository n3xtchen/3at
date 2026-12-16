# UI 接口规范

## 概述

前端使用 **React Context API** 管理全局状态，接口请求统一通过 `frontend/src/api/` 模块和共享 `apiClient`（`baseURL: '/api/v1'`、`withCredentials: true`）发出。开发环境中的 `/api` 请求由 Vite 代理到仓库内的 `backend/` 服务（默认 `http://127.0.0.1:8080`）。

后端采用 Cookie Session 认证（不向前端下发 JWT），支持正式账号与访客（Guest）两种会话态；全链路金额统一使用美分整数（`*_cents`）。

## 1. 认证与用户上下文 (`UserContext`)

管理正式账号的登录与注册动作；当前会话态（`userData`、`authChecked`）在 `App.tsx` 启动时通过 `GET /api/v1/users/me` 恢复，并在全局 401 响应时统一清理。

### 1.1 `UserContext` 状态与方法

| 名称 | 类型 / 参数 | 说明 |
| --- | --- | --- |
| `isLoading` | `boolean` | 登录或注册请求是否正在进行 |
| `errorMsg` | `string` | 后端返回的认证错误信息 |
| `handleLogin` | `{ values, saveUserData, navigate }` | 调用 `authApi.login`，成功后写入 `userData` 并跳转首页 |
| `handleRegister` | `{ values, navigate }` | 调用 `authApi.register`，成功后跳转登录页 |

### 1.2 认证与访客接口 (`frontend/src/api/auth.ts`)

| 接口 | 方法 | 权限 | 说明 |
| --- | --- | --- | --- |
| `/api/v1/users/register` | `POST` | 公开 | 注册正式账号 |
| `/api/v1/users/login` | `POST` | 公开 | 登录并建立 Cookie Session；若此前存在访客会话，自动合并访客购物车与订单 |
| `/api/v1/users/me` | `GET` | 访客或正式 | 返回当前 `SessionUser`（含 `is_guest` 标识），未建立会话返回 `401` |
| `/api/v1/users/logout` | `GET` | 公开 | 清除当前 Cookie Session |
| `/api/v1/users/guest` | `POST` | 公开 | 创建访客账号与 Session，用于免登录加购和结账 |
| `/api/v1/users/guest/upgrade` | `POST` | 访客或正式 | 将当前访客账号升级绑定为正式账号（提交 `username`、`email`、`password`） |
| `/api/v1/user/reset_password` | `POST` | 正式账号 | 重置当前登录用户密码 |

## 2. 购物车、履约与支付上下文 (`CartContext`)

管理持久化购物车、门店营业信息、履约模式（`pickup | delivery` × `asap | schedule`）、服务端统一定价试算（Quote）及下单流程。

### 2.1 `CartItem` 前端数据结构

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `number` | 购物车行 ID |
| `product_id` | `number` | 所属商品（SPU）ID |
| `variant_id` | `number` | 所选规格（SKU）ID |
| `item_code` | `string` | 菜品编号（如 `L17`、`A1`） |
| `name` / `title` | `string` | 商品展示名称 |
| `variant_name` | `string` | 规格展示名称（如 `Lunch Platter`、`Pt.`） |
| `img_path` | `string` | 经过图片兜底处理后的商品图片地址 |
| `options_hash` | `string` | 规范化修饰项与备注的 SHA-256 去重哈希 |
| `selected_modifiers` | `CartModifierDto[]` | 已选修饰项明细（含组/项名称与 `extra_price_cents`） |
| `special_instructions` | `string` | 单项烹饪备注 |
| `base_price_cents` | `number` | 规格基础单价（美分） |
| `modifiers_price_cents` | `number` | 修饰项加价合计（美分） |
| `unit_price_cents` | `number` | 单份合计价（美分） |
| `num` | `number` | 购买数量（对应后端 `quantity`） |
| `subtotal_cents` | `number` | 行小计（美分） |
| `schedule_key` | `string \| null` | 关联的时段规则键（如 `lunch_window`） |
| `is_orderable` | `boolean` | 在当前或预约履约时刻下是否可下单 |
| `unavailable_reason` | `string` | 不可售原因（如 `SOLD_OUT`、`OUT_OF_STOCK`、`LUNCH_ONLY`） |

### 2.2 `CartContext` 状态

| 名称 | 类型 | 说明 |
| --- | --- | --- |
| `cartItems` | `CartItem[]` | 当前用户的购物车条目列表 |
| `numOfCartItems` | `number` | 购物车商品总件数 |
| `cartSubtotalCents` | `number` | 商品小计（美分） |
| `cartTaxCents` | `number` | 税费（美分，优先取后端 `/orders/quote`） |
| `cartDeliveryFeeCents` | `number` | 配送费（美分，`pickup` 为 `0`） |
| `cartTotalWithTaxCents` | `number` | 含税、配送费与小费的总额（美分） |
| `serviceType` | `'pickup' \| 'delivery'` | 当前履约方式 |
| `fulfillmentMode` | `'asap' \| 'schedule'` | 即时取送或预约时间；门店打烊时自动切至 `schedule` |
| `scheduledAt` | `string` | 预约履约时刻（ISO 字符串） |
| `tipCents` | `number` | 顾客小费（美分） |
| `storeInfo` | `StoreInfoDto \| null` | 门店名称、地址、电话、时区、营业状态、营业与午市时段、税率、配送费及起送价 |
| `quote` | `OrderQuoteResponse` | 后端试算报价（空车或请求失败时使用同口径本地兜底） |
| `url` | `string` | 当前站点 origin |

### 2.3 `CartContext` 方法

| 方法 | 参数 | 说明 |
| --- | --- | --- |
| `ensureSession` | 无 | 若当前无登录/访客会话，自动调用 `POST /api/v1/users/guest` 建立访客态 |
| `getLoggedUserCart` | `forceSession?, overrideMode?, overrideScheduledAt?` | 调用 `GET /api/v1/carts/list`（带 `fulfillment_mode` / `scheduled_at`），刷新购物车与时段可用性 |
| `addToCart` | `request: AddCartItemRequest` | 自动确保会话后调用 `POST /api/v1/carts/create`（按 `variant_id` + 修饰项 + 备注去重累加） |
| `updateItem` | `id: number, num: number` | 调用 `POST /api/v1/carts/update` 更新数量；`num <= 0` 时转为删除 |
| `deleteItem` | `id: number` | 调用 `POST /api/v1/carts/delete` 删除指定购物车行 |
| `clearCart` | 无 | 调用 `POST /api/v1/carts/clear` 清空当前用户购物车 |
| `getProductCartQty` | `productId: number` | 统计某商品在购物车中的总件数（跨规格与修饰项汇总） |
| `findDirectCartItem` | `productId, variantId, expectedFixedOptionIds?` | 查找不含自定义修饰项和备注的直加购物车行 |
| `cashOrder` | `{ name?, details?, phone, city? }` | 调用 `POST /api/v1/orders` 提交货到付款 / 到店付订单，服务端事务内重算金额、校验时段与库存并清车 |
| `getUserOrders` | 无 | 调用 `GET /api/v1/orders` 获取当前会话用户的订单列表 |
| `payOnline` | 无 | 占位方法，实际在线支付流程位于 `Checkout` 页面并直接调用 `paymentsApi` |

### 2.4 门店、购物车、订单与支付接口

| 模块 | 接口 | 方法 | 权限 | 说明 |
| --- | --- | --- | --- | --- |
| `store.ts` | `/api/v1/store/info` | `GET` | 公开 | 获取门店营业状态、营业时间、午市窗口、预计备餐/配送时长、配送费、起送价与税率 |
| `cart.ts` | `/api/v1/carts/list` | `GET` | 访客或正式 | 获取当前用户购物车，支持 `fulfillment_mode` 与 `scheduled_at`（RFC3339）查询参数 |
| `cart.ts` | `/api/v1/carts/create` | `POST` | 访客或正式 | 提交 `variant_id`、`quantity`、`selected_modifiers`、`special_instructions` 加购 |
| `cart.ts` | `/api/v1/carts/update` | `POST` | 访客或正式 | 提交 `item_id`、`quantity` 更新数量 |
| `cart.ts` | `/api/v1/carts/delete` | `POST` | 访客或正式 | 提交 `item_id` 删除购物车行 |
| `cart.ts` | `/api/v1/carts/clear` | `POST` | 访客或正式 | 清空当前用户全部购物车行 |
| `orders.ts` | `/api/v1/orders/quote` | `POST` | 公开 | 提交订单项、履约模式、小费，返回服务端计算的 `subtotal_cents`、`tax_cents`、`delivery_fee_cents`、`total_cents` 及起送价判定 |
| `orders.ts` | `/api/v1/orders` | `POST` | 访客或正式 | 创建货到付款 / 到店付订单，事务内校验时段/修饰项/库存、冻结快照并清理已购购物车项 |
| `orders.ts` | `/api/v1/orders` | `GET` | 访客或正式 | 查询当前会话用户的订单列表 |
| `orders.ts` | `/api/v1/orders/:id` | `GET` | 访客或正式 | 查询当前会话用户的单个订单详情 |
| `payments.ts` | `/api/v1/payments/create-intent` | `POST` | 访客或正式 | 服务端校验并创建待支付订单与 Stripe `PaymentIntent`，返回 `order_id`、`order_number`、`total_cents`、`client_secret`（未配置 Stripe 返回 `503`） |
| `payments.ts` | `/api/v1/payments/:id/cancel` | `POST` | 访客或正式 | 校验 `buyer_id` 后取消未支付订单、取消 PaymentIntent 并按实扣数量回补库存 |
| `payments.ts` | `/api/v1/payments/:id/sync` | `POST` | 访客或正式 | 主动向 Stripe 查询 PaymentIntent 状态并幂等同步订单状态（用于前端支付完成后的及时刷新） |
| Webhook | `/api/v1/webhooks/stripe` | `POST` | 公开（签名校验） | 校验 `Stripe-Signature` 后幂等处理 `payment_intent.succeeded`、`payment_intent.canceled` 与 `payment_intent.payment_failed` |

## 3. 收藏夹上下文 (`WishListContext`)

仅对已登录的正式账号开放（访客调用会在前端抛出提示，后端路由挂在 `AuthRequired()` 下）。

### 3.1 `WishListContext` 状态与方法

| 名称 | 类型 / 参数 | 说明 |
| --- | --- | --- |
| `wishItems` | `FavoriteItem[]` | 收藏列表 |
| `likedProducts` | `number[]` | 已收藏的商品 ID 数组 |
| `numOfWishListItems` | `number` | 收藏总数 |
| `getLoggedUserWishList` | 无 | 调用 `GET /api/v1/favorites/list` 获取当前用户收藏 |
| `addToWishList` | `product_id: number` | 调用 `POST /api/v1/favorites/create`（重复收藏幂等） |
| `deleteFromWishList` | `product_id: number` | 调用 `POST /api/v1/favorites/delete` 取消收藏 |

### 3.2 收藏接口响应示例

```json
{
  "items": [
    {
      "id": 1,
      "favorite_id": 10,
      "product_id": 1,
      "default_variant_id": 2,
      "item_code": "L17",
      "name": "General Tso's Chicken",
      "title": "General Tso's Chicken",
      "description": "Crispy chicken in sweet and spicy sauce",
      "translations": {
        "zh": { "name": "左宗鸡" }
      },
      "price_cents": 1150,
      "img_path": "/images/demo/general-tso-chicken.svg",
      "category_id": 12,
      "category": {
        "id": 12,
        "category_name": "Combination Platters"
      }
    }
  ],
  "total": 1
}
```

## 4. 商品上下文 (`ProductContext`)

管理商品分类、完整菜单目录及单品详情，兼容多规格（`ProductVariantDto`）与修饰项（`ModifierGroupDto` / `ModifierOptionDto`）。

### 4.1 `Category` 与 `Product` 前端类型

`Category`：

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `number` | 分类 ID（映射自 DTO `category_id`） |
| `slug` | `string` | 分类唯一标识 |
| `category_name` / `name` | `string` | 分类名称 |
| `description` | `string` | 分类描述 |
| `translations` | `TranslationsMap` | 多语言文案 |
| `section_group` | `string` | 菜单分组标识（用于单页菜单分组导航） |
| `sort_order` | `number` | 排序权重 |

`Product`：

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `number` | 商品 ID（映射自 DTO `product_id`） |
| `item_code` | `string` | 菜品编号 |
| `category_id` / `category` | `number` / `Category` | 所属分类信息 |
| `name` / `title` | `string` | 商品名称 |
| `description` | `string` | 商品简介 |
| `translations` | `TranslationsMap` | 多语言文案 |
| `default_price_cents` | `number` | 默认规格价格（美分） |
| `img_path` / `raw_image_url` | `string` / `string \| null` | 兜底图片地址与原始实拍图地址（用于 0 图降级排版） |
| `is_featured` | `boolean` | 是否在主推轮播区展示 |
| `badge` | `string` | 角标文案（如 `Popular`） |
| `is_upsell` | `boolean` | 是否用于购物车凑单推荐 |
| `is_spicy` | `boolean` | 辣味标记 |
| `is_available` | `boolean` | 商品级可售开关 |
| `sort_order` | `number` | 排序权重 |
| `variants` | `ProductVariantDto[]` | 规格列表（含 `price_cents`、`stock`、`is_default`、`schedule_key`、`is_orderable`、`unavailable_reason`、`modifier_groups`） |

### 4.2 `ProductContext` 状态与方法

| 名称 | 类型 / 参数 | 说明 |
| --- | --- | --- |
| `categories` | `Category[]` | 全部分类列表 |
| `products` | `Product[]` | 全部商品列表（自动关联 `category.slug` 与 `section_group`） |
| `categoryProducts` | `Product[] \| null` | 指定分类下的商品列表 |
| `productInfo` | `Product \| null` | 当前查看的单个商品详情 |
| `getCategories` | 无 | 调用 `GET /api/v1/category/list`（后端同时提供 `GET /api/v1/categories` 与 `GET /api/v1/categories/:id`） |
| `getProducts` | 无 | 调用 `GET /api/v1/product/list`（后端同时提供 `GET /api/v1/products`） |
| `getCategoryProducts` | `id: number` | 调用 `GET /api/v1/product/list?category_id={id}` |
| `getProductDetails` | `id: string` | 调用 `GET /api/v1/products/{id}` |
