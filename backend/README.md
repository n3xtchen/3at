# gin-3at

## 1. 目的与背景

3at 在线点餐与履约后端服务（默认演示门店：3AT Bistro），采用 Go + Gin + GORM 单体分层架构，覆盖用户与访客会话、商品目录（SPU/SKU + 修饰项 + 营业时段）、购物车、收藏夹、门店信息、订单试算与下单，以及 Stripe 在线支付与 Webhook。

- 分层架构设计：包含 Router、Middleware、Handler、DTO、Service、Domain（Entity / Repository）、DAO、Model、Infrastructure 与 Importer。
- 支持集成测试与独立测试库隔离（`MYSQL_TEST_DB`，默认 `test_unit`）。
- 提供内置 Demo 数据种子（`internal/seed`）与 Excel 菜单幂等导入工具（`cmd/importmenu`）。

## 2. 整体架构概览

### 2.1 架构图

![架构图](./docs/architecture/arch.svg)

### 2.2 DDD 架构

![DDD 架构](./docs/architecture/ddd.svg)

### 2.3 架构模式说明

- 单体应用架构：所有业务模块集成在同一进程中，统一路由、Cookie Session 与数据库连接。
- RESTful JSON API，金额字段全链路使用美分整数（`int64`）。
- 通过环境变量与 `.env` 文件控制服务端口、数据库、Redis、Stripe 与门店级配置。

## 3. 系统模块与路由划分

所有业务接口均挂载在 `/api/v1` 前缀下，认证基于 Cookie Session（区分公开、`GuestOrAuthRequired` 访客/正式、`AuthRequired` 正式账号三级权限）：

| 模块 | 主要职责 | 主要接口 |
| --- | --- | --- |
| 用户与访客 | 注册、登录、登出、Session 校验、访客建会话与升级、密码重置 | `/api/v1/users/register`、`/login`、`/logout`、`/me`、`/guest`、`/guest/upgrade`、`/api/v1/user/reset_password` |
| 商品与分类 | 分类查询、商品与多规格/修饰项查询、实时时段可售状态判定 | `/api/v1/categories`、`/categories/:id`、`/category/list`、`/products`、`/products/:id`、`/product/list` |
| 门店信息 | 返回门店基础信息、营业状态、`store_hours`、`lunch_window` 与费用规则 | `/api/v1/store/info` |
| 购物车 | 按 `(user_id, variant_id, options_hash)` 持久化增删改查与清空 | `/api/v1/carts/list`、`/create`、`/update`、`/delete`、`/clear` |
| 收藏夹 | 正式用户商品收藏列表、幂等新增与删除 | `/api/v1/favorites/list`、`/create`、`/delete` |
| 订单与试算 | 统一定价试算、事务内下单（时段/修饰项/库存校验与快照冻结）、订单查询 | `/api/v1/orders/quote`、`/api/v1/orders`、`/api/v1/orders/:id` |
| 支付与 Webhook | 创建 Stripe PaymentIntent、取消并回补库存、主动同步状态、Webhook 验签回调 | `/api/v1/payments/create-intent`、`/:id/cancel`、`/:id/sync`、`/api/v1/webhooks/stripe` |

## 4. 技术选型

- 语言：Go 1.24.4
- 数据库：MySQL 8.0+（GORM）
- 缓存：Redis（`go-redis/v9`）
- 支付：Stripe（`stripe-go/v82`）
- 配置解析：`caarlos0/env/v11` + 内置 `.env` 加载器（`internal/config/config.go`）
- API 文档：Swagger（`swaggo/swag` + `gin-swagger`，非 `production` 环境暴露 `/swagger/index.html`）
- 热重载：[air-verse/air](https://github.com/air-verse/air)
- 测试：Go test（含集成测试与 `redismock/v9`）

### 4.1 主要 Go 依赖

| 组件 | 版本 | 说明 |
| --- | --- | --- |
| `github.com/caarlos0/env/v11` | `v11.3.1` | 环境变量结构体解析 |
| `github.com/gin-contrib/sessions` | `v1.0.4` | Gin Cookie Session 中间件 |
| `github.com/gin-gonic/gin` | `v1.10.1` | HTTP Web 框架 |
| `github.com/redis/go-redis/v9` | `v9.12.0` | Redis 客户端 |
| `github.com/stripe/stripe-go/v82` | `v82.5.1` | Stripe 支付与 Webhook 验签 SDK |
| `github.com/swaggo/files` | `v1.0.1` | Swagger 静态文件嵌入 |
| `github.com/swaggo/gin-swagger` | `v1.6.0` | Gin Swagger UI 中间件 |
| `github.com/swaggo/swag` | `v1.16.4` | Swagger 注解解析与文档生成 |
| `gorm.io/driver/mysql` | `v1.6.0` | GORM MySQL 驱动 |
| `gorm.io/gorm` | `v1.30.0` | ORM 框架 |

## 5. Quick Start

### 5.1 环境变量设置

```bash
cp .env.example .env
```

按需配置 MySQL（`MYSQL_*` 与隔离测试库 `MYSQL_TEST_DB`）、Redis（`REDIS_*`）、`APP_SECRET`、`STRIPE_*` 以及门店参数（`STORE_*`、`TAX_RATE`、`DELIVERY_FEE_CENTS`、`MIN_DELIVERY_SUBTOTAL_CENTS`）。

### 5.2 初始化数据库与菜单导入

```bash
# 仅迁移表结构并写入空表种子
go run ./cmd/db

# 或启动服务时自动迁移并写入内置 3AT Bistro 演示菜单（非 production 环境）
go run ./cmd/server --seed

# 从 Excel 菜单表幂等导入完整商品目录
go run ./cmd/importmenu --file /path/to/menu_catalog.xlsx [--image-map images.json] [--reset]
```

### 5.3 文档生成

```bash
swag init -g main.go -d ./cmd/server,./internal/handler,./internal/dto,./internal/service,./internal/domain/entity --parseInternal
```

### 5.4 启动服务与热重载

```bash
# 直接运行
go run ./cmd/server

# 使用 air 热重载
air -c .air.toml
```

### 5.5 执行测试

```bash
MYSQL_TEST_DB=test_unit go test -count=1 ./...
```

> `-count=1` 可跳过测试缓存；数据库测试默认使用独立的 `MYSQL_TEST_DB`（缺省为 `test_unit`），避免影响运行库 `MYSQL_DB`。

## 6. 目录结构

```text
backend/
├── cmd/                        # CLI 入口（server / db / importmenu）
├── docs/                       # 架构图与 Swagger 生成产物
├── internal/                   # 内部业务包
│   ├── config/                 # 环境变量与 .env 加载
│   ├── router/                 # Gin 路由注册
│   ├── middleware/             # Cookie Session 与鉴权中间件
│   ├── dto/                    # 请求与响应 DTO
│   ├── handler/                # HTTP 处理器
│   ├── service/                # 业务逻辑与事务编排
│   ├── domain/                 # 领域实体与仓储接口
│   ├── dao/                    # GORM 数据访问实现
│   ├── model/                  # GORM 数据模型与统一 AutoMigrate
│   ├── infrastructure/         # Stripe 支付网关与基础设施适配
│   ├── importer/               # Excel 菜单幂等导入与巡检
│   ├── pkg/                    # MySQL / Redis 初始化工具
│   ├── seed/                   # 内置演示数据种子与自动初始化
│   ├── integration_test/       # 端到端 HTTP 集成测试
│   └── testutils/              # 测试数据库工具
├── .air.toml                   # Air 热重载配置
├── .env.example                # 环境变量模板
├── go.mod                      # Go 模块定义
├── go.sum                      # Go 依赖校验和
└── README.md                   # 后端说明文档
```

## 7. 功能现状

- 用户与会话
    - [x] 用户注册、登录、登出与当前会话查询（`/users/me`）
    - [x] 访客静默建会话、访客下单及账号升级合并购物车/订单
    - [x] 用户密码重置
    - [ ] 用户个人资料更新
- 菜单与门店
    - [x] 分类与多规格/修饰项商品查询（含多语言 `translations` 与实时时段可售计算）
    - [x] 门店营业状态、营业时间、午市时段与费用配置查询（`/store/info`）
    - [x] Excel 菜单幂等导入 CLI（`cmd/importmenu`）与内置 Demo 种子
    - [ ] 后台管理端分类/商品 CRUD 接口
- 购物车、收藏夹与订单
    - [x] 购物车持久化增删改查与清空（支持按规格、修饰项与备注去重）
    - [x] 正式用户收藏夹列表、幂等收藏与取消收藏
    - [x] 订单统一定价试算（`/orders/quote`）与 `[pickup | delivery] × [asap | schedule]` 履约校验
    - [x] 订单事务下单（服务端算价、限量库存扣减、快照冻结、已购购物车清理）与订单查询
- 支付集成
    - [x] Stripe PaymentIntent 创建、订单取消与库存回补、状态主动同步与 Webhook 验签回调
    - [ ] 退款流程与数据统计分析
