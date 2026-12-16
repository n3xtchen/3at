# 3at 前后端整改与延续开发记录

> 记录日期：2026-07-19
> 最近更新：2026-12-16
> 当前状态：阶段一至阶段三、访客下单、支付同步、Tailwind 迁移、商品规格/修饰项重构、单页双端菜单与履约链路均已完成；仅剩阶段四类型收紧与性能优化待办
> 适用仓库：当前仓库 `frontend/` React 前端 + `backend/` Gin 后端

## 1. 目标与当前仓库结构

前后端统一维护在同一 Git 仓库中：

```text
3at/
├── frontend/                   React + TypeScript + Vite + Tailwind CSS 前端
├── backend/                    Gin + GORM 后端
├── docs/
│   ├── UI_INTERFACE_SPEC.md
│   ├── PRODUCT_DATA_MODEL_DESIGN.md
│   └── REMEDIATION_PLAN.md
├── scripts/
│   └── dev.sh
├── Makefile
└── README.md
```

前端开发服务器通过 Vite 代理直接联调仓库内的 `backend/`：

```text
/api -> http://127.0.0.1:8080
```

认证、商品、购物车、收藏夹、门店信息、试算、订单与在线支付均已统一到 `backend/` 的 `/api/v1` 契约，不再依赖早期独立的 `5001` 订单服务或 `4242` 支付服务。

## 2. 已完成里程碑

### 2.1 阶段一至阶段三（基础整改与在线支付）

- 整合后端代码并完成目录重构（`frontend/`、`backend/`、`docs/`），测试库通过 `MYSQL_TEST_DB` 与运行库隔离。
- 修正 Session 中间件并发问题、未登录返回 `401`、登录响应脱敏、登出清理 Session key，新增 `GET /api/v1/users/me`。
- 完成统一前端 API Client（`frontend/src/api/client.ts`），统一配置 `/api/v1`、Cookie `withCredentials: true` 及 401 Session 失效清理。
- 完成购物车与收藏夹持久化接口、Session 用户隔离、重复收藏幂等及集成测试。
- 完成订单安全整改：服务端查询真实价格与库存、事务内扣减库存与清理已购购物车项、按 `buyer_id` 限制订单查询。
- 完成 Stripe 在线支付链路：`POST /api/v1/payments/create-intent`、`POST /api/v1/payments/:id/cancel`、`POST /api/v1/payments/:id/sync` 与 `POST /api/v1/webhooks/stripe`（签名校验与幂等状态同步）。

### 2.2 近期演进（访客、菜单模型与履约链路）

- 访客下单与账号升级：新增 `POST /api/v1/users/guest` 与 `POST /api/v1/users/guest/upgrade`，登录或升级时自动合并访客购物车与订单。
- 前端样式与结账体验重构：移除 Bootstrap，迁移至 Tailwind CSS v4，新增 `CartDrawer` 与统一 `Checkout` 结账页，收敛 `/cart`、`/products`、`/categories`、`/onlinepay`、`/cashorder` 等旧路由。
- 商品数据模型升级：重构为 `Category` + `Product` + `ProductVariant` + `ModifierGroup` / `ModifierOption` + `StoreSchedule`，全链路金额统一改为美分整数（`int64`），新增 `cmd/importmenu` 幂等 Excel 导入 CLI（详见 [`PRODUCT_DATA_MODEL_DESIGN.md`](PRODUCT_DATA_MODEL_DESIGN.md)）。
- 单页双端菜单与履约链路：新增 `GET /api/v1/store/info`、`POST /api/v1/orders/quote`、`POST /api/v1/carts/clear`，打通 `[pickup | delivery] × [asap | schedule]` 履约校验、营业时间与午市时段校验及可配置税率/配送费/起送价。
- 本地开发效率与品牌统一：新增 `scripts/dev.sh`、`make dev-seed`、`make stripe-listen` 与 `cmd/server --seed`；演示门店品牌统一为 **3AT Bistro** 并扩充内置 Demo 菜单与 SVG 图片。

## 3. 当前明确未完成（阶段四待办）

- 恢复 `frontend/tsconfig.json` 中的 `"noImplicitAny": true`，继续清理 Context 和组件中的历史 `any`。
- 页面级动态导入（code splitting）与大 Bundle 优化。
- 后台管理端商品/分类/门店配置写接口，以及支付退款流程与数据统计。

## 4. 核心契约索引

为避免多份文档重复维护导致漂移，具体字段与接口定义以对应权威文档为准：

- 前端 Context、类型定义与全部 `/api/v1` 接口契约：见 [`docs/UI_INTERFACE_SPEC.md`](UI_INTERFACE_SPEC.md)。
- 商品目录、修饰项、营业时段、美分算价与订单快照数据模型：见 [`docs/PRODUCT_DATA_MODEL_DESIGN.md`](PRODUCT_DATA_MODEL_DESIGN.md)。
- 后端模块划分、依赖、命令与目录结构：见 [`backend/README.md`](../backend/README.md) 与 [`backend/docs/swagger.yaml`](../backend/docs/swagger.yaml)。

## 5. 后端配置约定

配置代码（`backend/internal/config/config.go`）与模板（`backend/.env.example`）保持同一套命名：

```env
APP_ENV=development
APP_PORT=8080
APP_SECRET=change-me
APP_SEED_DATA=false

MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=
MYSQL_DB=test
MYSQL_TEST_DB=test_unit

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

STRIPE_SECRET_KEY=
STRIPE_WEBHOOK_SECRET=
STRIPE_CURRENCY=usd

STORE_NAME="3AT Bistro"
STORE_ADDRESS="123 Main St, New York, NY 10001"
STORE_PHONE="(212) 555-0199"
STORE_TIMEZONE=America/New_York
TAX_RATE=0.06625
DELIVERY_FEE_CENTS=300
MIN_DELIVERY_SUBTOTAL_CENTS=1500
```

本地 `.env` 不提交。生产环境必须配置独立的 `APP_SECRET` 与 Stripe 密钥，且 `APP_ENV=production` 时禁止自动 Seed 与暴露 Swagger UI。

## 6. 阶段四验收标准

- `frontend/tsconfig.json` 恢复 `noImplicitAny: true` 且 `npm run typecheck` 通过。
- API DTO 不再通过 `any` 透传到组件。
- 登录、访客升级、购物车、收藏夹、试算、下单和支付保持完整自动化测试覆盖。
- 路由页面和支付模块采用动态导入，降低首屏入口 chunk 体积。
