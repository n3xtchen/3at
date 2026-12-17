# 3at

基于 React、TypeScript、Vite、Tailwind CSS 和 Gin 的 3at 全栈在线点餐与履约项目（默认演示门店：3AT Bistro）。前端位于 [`frontend/`](frontend/)，后端位于 [`backend/`](backend/)，项目文档位于 [`docs/`](docs/)。商品、用户、购物车和收藏夹状态由前端 Context 管理，页面通过 React Router 的 hash 路由组织。

## 快速开始

### 一键启动本地全栈

仓库根目录提供 [`Makefile`](Makefile) 与 [`scripts/dev.sh`](scripts/dev.sh)：

```bash
make dev          # 同时启动后端与前端开发服务器
make dev-seed     # 自动建表、写入内置 Demo 菜单数据（表为空时）并启动前后端
make stripe-listen # 转发 Stripe 测试 Webhook 到本地后端
```

### 前端

```bash
cd frontend
npm install
cp .env.example .env
npm run dev
```

默认开发服务器为 `http://localhost:5173`。Vite 会把 `/api` 请求代理到 `http://127.0.0.1:8080`（可通过 `VITE_API_PROXY_TARGET` 覆盖）。

### 后端

```bash
cd backend
cp .env.example .env   # 配置 MySQL、Redis、APP_SECRET、Stripe 与门店参数
go mod download
go test ./...
go run ./cmd/db
go run ./cmd/server
```

后端默认监听 `http://127.0.0.1:8080`。`go run ./cmd/server` 启动时会默认执行幂等的数据库表结构自动迁移（仅建表与加字段，不写入测试数据）；如需在本地开发环境写入内置 3AT Bistro 演示菜单（表为空时），可使用 `go run ./cmd/server --seed`、设置 `APP_SEED_DATA=true`，或在根目录运行 `make dev-seed` / `make backend-dev-seed`（也可单独运行 `go run ./cmd/db`）。

如需从 Excel 菜单表导入完整商品目录，可运行菜单导入 CLI：

```bash
cd backend
go run ./cmd/importmenu --file /path/to/menu_catalog.xlsx [--image-map images.json] [--reset]
```

## 可用命令

根目录 `Makefile` 常用目标：

| 命令 | 作用 |
| --- | --- |
| `make dev` | 启动前后端本地开发服务 |
| `make dev-seed` | 启动前后端并在空表时初始化演示数据 |
| `make stripe-listen` | 通过 Stripe CLI 转发支付 Webhook 到 `/api/v1/webhooks/stripe` |
| `make frontend-dev` | 仅启动前端 Vite 开发服务器 |
| `make frontend-test` | 运行前端单元测试 |
| `make frontend-typecheck` | 运行前端 TypeScript 类型检查 |
| `make frontend-build` | 构建前端生产产物到 `frontend/build/` |
| `make backend-dev` | 仅启动后端 Gin 服务 |
| `make backend-dev-seed` | 启动后端并自动迁移及写入演示数据 |
| `make backend-db` | 执行数据库迁移 |
| `make backend-test` | 在独立测试库（默认 `MYSQL_TEST_DB=test_unit`）执行后端测试 |
| `make backend-build` | 编译后端全部包 |

生产部署与运维命令统一收口在独立的 [`deploy/Makefile`](deploy/Makefile)（与根目录本地开发 `Makefile` 隔离），执行 `make -f deploy/Makefile help` 查看全部目标，完整流程与边界说明见 [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md)。

前端命令（在 `frontend/` 下执行，或使用 `npm --prefix frontend ...`）：

| 命令 | 作用 |
| --- | --- |
| `npm run dev` | 启动 Vite 开发服务器 |
| `npm run build` | 构建生产文件到 `frontend/build/` |
| `npm run test:run` | 执行一次测试 |
| `npm test` | 监听模式运行测试 |
| `npm run typecheck` | 执行 TypeScript 检查 |
| `npm audit` | 检查依赖安全问题 |

## 环境变量

前端本地配置写入 `frontend/.env`，不要提交真实密钥（完整模板见 [`frontend/.env.example`](frontend/.env.example)）：

- `VITE_GOOGLE_MAPS_API_KEY`：结账页地址自动补全所需的 Google Maps Key。
- `VITE_STRIPE_PUB_KEY`：Stripe 公钥。

后端本地配置写入 `backend/.env`（完整模板见 [`backend/.env.example`](backend/.env.example)），包含 MySQL（含隔离测试库 `MYSQL_TEST_DB`）、Redis、`APP_SECRET`、`APP_SEED_DATA`、Stripe 密钥与 Webhook Secret，以及门店级参数（`STORE_NAME`、`STORE_ADDRESS`、`STORE_PHONE`、`STORE_TIMEZONE`、`TAX_RATE`、`DELIVERY_FEE_CENTS`、`MIN_DELIVERY_SUBTOTAL_CENTS`）。

## 目录结构

```text
3at/
├── frontend/                 React + TypeScript + Vite + Tailwind CSS 前端工程
│   ├── public/               静态公共资源与 Demo 菜品 SVG
│   └── src/
│       ├── api/              后端 API 客户端与模块封装
│       ├── assets/           图片与 SVG 等静态资源
│       ├── components/       菜单页、购物车抽屉、地址、支付、布局与通用组件
│       ├── contexts/         用户、商品、购物车/履约、收藏夹全局状态
│       ├── copy/             前端文案常量
│       ├── pages/            按路由划分的页面组件
│       ├── types/            前端 TypeScript API 类型定义
│       ├── utils/            金额格式化、菜单规则、预约时段、电话与图片兜底工具
│       ├── App.tsx           路由及 Context Provider 组合
│       └── index.tsx         应用入口与全局样式
├── backend/                  Gin + GORM 后端服务、模型与路由
│   ├── cmd/                  CLI 入口（server / db / importmenu）
│   ├── docs/                 后端架构图与 Swagger 文档
│   └── internal/             模型、领域层、DAO、Service、Handler、Importer、Seed、Router
├── deploy/                   生产部署运维 Makefile 与 Nginx 配置
│   ├── Makefile              生产发布、配置推送、热重载、回滚与镜像升级入口
│   └── nginx/                生产 Nginx 站点配置（只读挂载到 web 容器）
├── docs/                     项目级接口规范、数据模型设计、部署手册与整改记录
├── scripts/                  本地启动与生产发布/同步/检查/镜像升级/菜单导入脚本
├── docker-compose.yml        生产 5 容器编排（cloudflared / web / backend / mysql / redis）
├── .env.prod.example         生产环境变量模板
└── Makefile                  根目录本地开发快捷命令
```

## 后端与接口说明

当前前端通过 Vite 代理访问仓库内的 [`backend/`](backend/)（`/api` → `http://127.0.0.1:8080`）。

- 认证与访客：基于 Cookie Session，支持正式账号注册/登录/登出、访客静默建会话下单，以及访客账号升级并合并购物车/订单。
- 商品目录与履约：支持 SPU/SKU（规格）与修饰项（Modifiers）、门店营业时间与午市时段判定、`[Pickup | Delivery] × [ASAP | Schedule]` 履约模式及服务端统一定价试算（`/api/v1/orders/quote`）。
- 订单与在线支付：订单金额、税费、配送费、起送价、库存扣减与购物车清理均由后端在数据库事务内按美分整数计算；在线支付已集成到 Go 后端（`/api/v1/payments/create-intent`、`/:id/cancel`、`/:id/sync` 与 `/api/v1/webhooks/stripe`）。

详细的前后端接口与 Context 约定见 [`docs/UI_INTERFACE_SPEC.md`](docs/UI_INTERFACE_SPEC.md)，商品与交易数据模型见 [`docs/PRODUCT_DATA_MODEL_DESIGN.md`](docs/PRODUCT_DATA_MODEL_DESIGN.md)，生产部署与运维手册见 [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md)，后端模块说明见 [`backend/README.md`](backend/README.md)。
