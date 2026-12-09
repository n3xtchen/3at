# 3at 前后端整改与延续开发设计

> 记录日期：2026-07-19
> 最近更新：2026-12-09
> 当前阶段：阶段一、阶段二、订单安全整改、统一 API Client 与阶段三在线支付（PaymentIntent + Webhook）已完成
> 适用仓库：当前仓库根目录的 React 前端 + `backend/gin-3at/` Gin 后端

## 1. 目标和范围

本项目后续以同一个 Git 仓库维护前端和后端：

```text
3at/
├── src/                 React + TypeScript + Vite 前端
├── backend/gin-3at/     Gin + GORM 后端
├── README.md
├── UI_INTERFACE_SPEC.md
└── REMEDIATION_PLAN.md
```

本文件是后续开发的主线记录。每完成一个阶段，应同时更新：

1. 本文件的状态和验收结果。
2. `UI_INTERFACE_SPEC.md` 的接口说明。
3. 前端和后端对应的自动化测试。
4. README 的启动和联调说明。

目标不是继续兼容旧的 `5001` 订单服务，而是让前端通过 Vite 代理直接联调仓库内的 `gin-3at`：

```text
/api                    -> http://127.0.0.1:8080
/create-payment-intent  -> http://localhost:4242（仅在支付服务继续独立运行时保留）
```

订单和用户接口统一使用 `gin-3at`。不能把旧服务的 Token、订单路径或响应结构重新混入当前实现。

## 2. 当前基线（阶段一完成）

### 已完成

- 已将 `../gin-3at` 整合到 `backend/gin-3at/`。
- 整合时排除了 `.git/`、`.env`、日志、临时目录、编译产物和本地代理配置。
- 已修正后端测试数据库重置逻辑，避免旧表结构、外键和 Seed 数据污染测试。
- 已修正 Session 中间件不应保存全局 `gin.Context` 的并发问题。
- 未登录请求返回 401，不再依赖可能触发 panic 的 `MustGet`。
- 新增 `GET /api/v1/users/me`，支持前端启动时校验 Cookie Session。
- 修正 logout 删除错误 Session key 的问题。
- 登录响应不返回密码。
- 新增 `GET /api/v1/orders` 和 `GET /api/v1/orders/:id`，并按当前用户限制订单读取范围。
- 前端已经接入 Session 校验、后端 logout 和订单查询。
- 货到付款已经使用 `POST /api/v1/orders`，请求结构与后端 DTO 对齐。
- 已新增购物车持久化模型、接口和 Session 用户隔离。
- 已新增收藏夹持久化模型、接口和重复收藏幂等处理。
- 购物车会校验商品存在性、数量和库存；收藏夹会校验商品存在性。
- 已增加购物车/收藏夹集成测试，覆盖未登录、CRUD、重复收藏和跨用户访问。
- 前端购物车和收藏夹已改为调用真实后端接口，不再依赖 Mock 空数组。
- 前端 API 请求已移除购物车和收藏夹的伪 Token 请求头，统一携带 Cookie Session。
- 已新增统一 `src/api/client.ts`、认证、商品、购物车、收藏夹和订单 API 模块。
- API Client 统一设置 `/api/v1`、Cookie credentials，并集中处理 401 Session 失效。
- 前端启动时无条件调用 `/users/me`，路由保护只依赖真实 Session 状态，不再依赖本地 Token 标记。
- 订单创建已改为服务端查询商品真实价格、锁定商品行、校验库存并计算金额。
- 地址、订单、订单明细、库存扣减和购物车清理已放入同一个数据库事务。
- 前端下单不再提交 `amount` 和 `price`，成功后会重新加载购物车。
- 新增订单安全集成测试，覆盖客户端金额篡改、库存扣减、购物车清理和失败无部分写入。
- 前端 TypeScript、测试环境、Context 基础类型和异常提示已整理。
- 后端 `go test ./...`、前端 `npm run typecheck`、`npm run test:run` 和 `npm run build` 均已通过。
- 阶段二新增集成测试覆盖购物车未登录、创建、重复加入、更新、删除、跨用户访问，以及收藏夹重复收藏和删除。
- 阶段三在线支付已完成：`stripe-go` 网关与 Mock 网关、Order `payment_intent_id` 字段、`POST /api/v1/payments/create-intent`、`POST /api/v1/payments/:id/cancel`、`POST /api/v1/webhooks/stripe`（签名校验与幂等状态同步）。
- 前端已新增 `src/api/payments.ts`，并完成 `OnlinePay.tsx` 两步流程改造及 `OrderDetails.tsx` 订单详情查询与状态刷新。

### 当前明确未完成

- 逐步恢复 `noImplicitAny: true`，继续清理 Context 和组件中的历史 `any`。
- 页面级动态加载和大 Bundle 优化。

当前 8080 端口若仍运行 `../gin-3at` 的旧进程，必须停止后从 `backend/gin-3at/` 重启；源码已经整合，但运行中的旧进程不会自动更新。

## 3. 认证和 Session 设计

### 3.1 认证原则

后端使用 Cookie Session，不使用前端 JWT。浏览器应自动携带 Session Cookie，前端不再把 `access_token` 或 `refresh_token` 作为可信认证信息发送给后端。

生产环境 Session Cookie 必须满足：

- `HttpOnly=true`
- HTTPS 下 `Secure=true`
- 根据部署拓扑配置 `SameSite`
- 明确 Cookie Path
- 跨域部署时同时配置 CORS credentials 和 CSRF 防护

### 3.2 接口

```text
POST /api/v1/users/register
POST /api/v1/users/login
GET  /api/v1/users/me
GET  /api/v1/users/logout
```

登录成功响应只包含非敏感用户信息：

```json
{
  "message": "User logged in successfully",
  "user": {
    "id": 1,
    "username": "john_doe",
    "email": "john_doe@example.com"
  }
}
```

`/users/me` 成功时返回用户信息，Session 无效时返回 401：

```json
{
  "id": 1,
  "username": "john_doe",
  "email": "john_doe@example.com"
}
```

### 3.3 前端状态流程

1. 应用启动时调用 `/users/me`。
2. 200：恢复用户状态并加载购物车、收藏夹。
3. 401：清理本地展示状态，跳转登录页。
4. 登录成功：保存展示信息，不把伪 Token 当作后端凭证。
5. 登出：先调用 `/users/logout`，再清理前端状态。
6. 任意 API 返回 401：统一处理 Session 失效，避免每个 Context 各自实现。

## 4. 统一 API Client 设计

已新增:

```text
src/api/client.ts
src/api/auth.ts
src/api/products.ts
src/api/cart.ts
src/api/favorites.ts
src/api/orders.ts
src/types/api.ts
```

基础 Client 约定：

```ts
axios.create({
  baseURL: '/api/v1',
  withCredentials: true,
});
```

约定：

- Context 只管理状态和页面需要的动作。
- URL、请求参数和响应 DTO 放在 `src/api/`。
- 所有 API 错误统一转换为可展示的错误对象。
- 401 统一触发 Session 失效流程。
- 不再在每个 Context 中重复拼接请求头。
- 后端响应不得直接使用 `any` 传播到组件。

最终应恢复：

```json
"noImplicitAny": true
```

## 5. 购物车设计（阶段二，已完成基础闭环）

### 5.1 数据模型

建议新增后端模型：

```text
Cart
- id
- user_id
- created_at
- updated_at

CartItem
- id
- cart_id
- product_id
- quantity
- created_at
- updated_at
```

约束：

- 一个用户只能有一个 active cart。
- `(cart_id, product_id)` 唯一，重复加入时更新数量。
- `quantity >= 1`。
- 商品删除或下架时，购物车读取应能安全处理。
- 所有 Cart 查询必须从 Session 的 user_id 推导用户，不能信任 body 中的 user_id。

### 5.2 接口契约

为减少前端重写，暂时沿用当前路径：

```text
GET  /api/v1/carts/list
POST /api/v1/carts/create
POST /api/v1/carts/update
POST /api/v1/carts/delete
```

新增请求：

```json
POST /api/v1/carts/create
{
  "product_id": 1,
  "quantity": 2
}
```

```json
POST /api/v1/carts/update
{
  "item_id": 10,
  "quantity": 3
}
```

```json
POST /api/v1/carts/delete
{
  "item_id": 10
}
```

建议统一返回：

```json
{
  "items": [
    {
      "id": 10,
      "product_id": 1,
      "name": "Smartphone X",
      "price": 699.99,
      "image_url": "https://example.com/image.jpg",
      "quantity": 2,
      "subtotal": 1399.98
    }
  ],
  "total_quantity": 2,
  "total_amount": 1399.98
}
```

### 5.3 服务端处理规则

当前已实现：

- 新增前检查商品存在、未删除、库存充足。
- 重复加入同一商品时累加数量，而不是创建重复购物车项。
- 更新数量时重新检查库存。
- 删除时校验该 item 属于当前用户。
- 读取时预加载商品必要字段，并返回前端展示 DTO。
- 所有用户身份均从 Cookie Session 获取，不接受 body 中的 user_id 或 boss_id。

后续订单事务完成后补充：

- 订单成功后清理对应购物车项。
- 订单创建过程中的库存锁定和购物车清理保持同一事务。

当前接口已经注册为：

```text
GET  /api/v1/carts/list
POST /api/v1/carts/create
POST /api/v1/carts/update
POST /api/v1/carts/delete
```

- 新增前检查商品存在、未删除、库存充足。
- 更新数量时重新检查库存。
- 删除时校验该 item 属于当前用户。
- 读取时预加载商品必要字段，但不把完整内部模型直接暴露给前端。
- 订单创建成功后，只清理实际购买成功的购物车项。

## 6. 收藏夹设计（阶段二，已完成基础闭环）

### 6.1 数据模型

建议新增：

```text
Favorite
- id
- user_id
- product_id
- created_at
- updated_at
```

约束：

- `(user_id, product_id)` 唯一。
- 新增操作幂等，重复收藏不产生重复记录。
- 删除操作只允许删除当前用户自己的记录。

### 6.2 接口契约

当前已实现以下接口，并全部置于 Session 认证组中：

```text
GET  /api/v1/favorites/list
POST /api/v1/favorites/create
POST /api/v1/favorites/delete
```

请求建议：

```json
POST /api/v1/favorites/create
{
  "product_id": 1
}
```

```json
POST /api/v1/favorites/delete
{
  "product_id": 1
}
```

收藏接口不需要 `boss_id`。前端已移除该参数，后端也不会从客户端读取用户身份字段。

重复收藏同一商品返回成功但不会创建第二条记录；删除不存在的收藏返回 404。

## 7. 订单设计（安全整改已完成）

### 7.1 创建请求

前端只提交商品 ID、数量和收货地址：

```json
{
  "address": {
    "name": "John Doe",
    "phone": "13800138000",
    "address": "123 Main Street"
  },
  "order_items": [
    {
      "product_id": 1,
      "quantity": 2
    }
  ]
}
```

客户端不应把 `amount` 和可信 `price` 作为最终依据。

### 7.2 后端事务流程

`POST /api/v1/orders` 当前已经在一个数据库事务内完成：

1. 从 Session 获取 buyer_id。
2. 校验地址姓名、手机号和地址长度。
3. 校验订单项非空、数量大于 0。
4. 查询所有商品真实价格和库存。
5. 重新计算每项小计和订单总价。
6. 锁定或再次校验库存，避免超卖。
7. 创建地址快照。
8. 创建订单和订单明细。
9. 扣减库存。
10. 清理对应购物车项。
11. 任一步骤失败则整体回滚。

### 7.3 订单响应

```json
{
  "id": 1,
  "order_number": "202607190001",
  "amount": 1399.98,
  "status": 1,
  "address": {
    "name": "John Doe",
    "phone": "13800138000",
    "address": "123 Main Street"
  },
  "items": [
    {
      "id": 10,
      "product_id": 1,
      "product_name": "Smartphone X",
      "quantity": 2,
      "price": 699.99,
      "total": 1399.98
    }
  ],
  "created_at": "2026-07-19T10:00:00Z"
}
```

订单状态约定：

```text
1 = 未支付
2 = 已支付
3 = 已取消
4 = 已退款
5 = 已完成
```

### 7.4 查询接口

```text
GET /api/v1/orders
GET /api/v1/orders/:id
```

查询接口必须按 Session 限制 buyer_id，不能允许用户通过修改路径参数读取其他用户的订单。

## 8. 在线支付设计（阶段三）

在线支付在后端完成前，前端应隐藏入口或显示“支付服务尚未启用”，不能让用户进入一个必然失败的流程。

如果继续使用 Stripe，建议接口为：

```text
POST /api/v1/payments/create-intent
POST /api/v1/payments/:id/cancel
POST /api/v1/webhooks/stripe
```

流程：

1. 前端提交地址和购物车商品 ID/数量。
2. 后端按订单流程重新计算金额并创建待支付订单。
3. 后端创建 Stripe PaymentIntent。
4. 返回 `client_secret` 和订单 ID。
5. 前端使用 `PaymentElement` 完成支付。
6. Stripe Webhook 验证支付结果并更新订单状态。
7. 前端通过订单查询接口刷新最终状态。

不能仅根据前端 `confirmPayment` 成功就把订单标记为已支付。

## 9. 后端配置设计

配置代码和示例必须使用同一套命名：

```env
APP_ENV=development
APP_PORT=8080
APP_SECRET=change-me

MYSQL_HOST=127.0.0.1
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=
MYSQL_DB=test

REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

本地 `.env` 不提交。生产环境必须使用独立 Secret，不能使用示例值。

## 10. 开发顺序和验收标准

### 阶段二：购物车和收藏夹

实现顺序：

1. 添加 GORM 模型和迁移。
2. 添加 Repository 接口和 DAO。
3. 添加 Service 校验 Session、商品和数量。
4. 添加 DTO 和 Handler。
5. 注册路由。
6. 添加后端 Handler/Integration 测试。
7. 添加前端 API Client 和 Context 接入。
8. 添加前端组件测试。

验收：

- 登录用户可以新增、更新、删除自己的购物车项。
- 未登录请求返回 401。
- 修改其他用户 item 返回 404 或 403，不泄露数据。
- 重复收藏不会生成重复记录。
- 商品不存在或库存不足时返回 400。
- 前端不再收到固定空数组。

### 阶段三：订单安全和支付

验收：

- 修改前端 amount/price 不会改变最终订单金额。
- 订单创建具有事务性。
- 订单查询只能看到当前用户数据。
- 支付成功必须由 Webhook 或后端可信结果确认。
- 支付失败不会把订单标记为已支付。

### 阶段四：类型、测试和性能

验收：

- 恢复 `noImplicitAny: true`。
- API DTO 不再通过 `any` 传到组件。
- 登录、Session、购物车、收藏夹、订单和支付有自动化测试。
- 页面和支付模块使用动态导入。
- JS 入口 chunk 降低到合理范围，或明确配置并解释拆分策略。

## 11. 当前提交边界

本阶段提交包含：

- 后端整合到 `backend/gin-3at/`。
- 第一阶段 Session、用户和订单查询整改。
- 阶段二购物车和收藏夹持久化闭环。
- 订单金额、库存、事务和购物车清理整改。
- 前端统一 API Client 和真实 Session 路由保护。
- 前端工程、类型、测试和文档整理。

当前变更仍不宣称完成：

- Stripe PaymentIntent、支付确认和 Webhook。
- 恢复 `noImplicitAny: true` 和进一步性能优化。

后续开发从“在线支付设计”开始。每次继续工作前，先阅读本文件的“当前基线”和“当前提交边界”，避免重复实现或重新引入旧的 5001/Token 契约。
