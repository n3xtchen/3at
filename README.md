# 3at

基于 React、TypeScript、Vite、Tailwind CSS 和 Gin 的 3at 全栈在线点餐与履约项目（默认演示门店：3AT Bistro）。前端位于 [`frontend/`](frontend/)，后端位于 [`backend/`](backend/)，项目文档位于 [`docs/`](docs/)。商品、用户、购物车和收藏夹状态由前端 Context 管理，页面通过 React Router 的 hash 路由组织。

## 快速开始

### 前端

```bash
cd frontend
npm install
cp .env.example .env
npm run dev
```

默认开发服务器为 `http://localhost:5173`。Vite 会把 `/api` 请求代理到 `http://127.0.0.1:8080`。

### 后端

```bash
cd backend
cp .env.example .env   # 配置 MySQL、Redis 和 APP_SECRET
go mod download
go test ./...
go run ./cmd/db
go run ./cmd/server
```

后端默认监听 `http://127.0.0.1:8080`。首次启动或模型变更后先执行 `go run ./cmd/db` 初始化表结构，再执行 `go run ./cmd/server`；如需在启动时自动建表并写入内置测试数据（表为空时），可使用 `go run ./cmd/server --seed`、设置 `APP_SEED_DATA=true`，或在根目录运行 `make dev-seed` / `make backend-dev-seed`。

也可在仓库根目录通过 [`Makefile`](Makefile) 执行常用命令（如 `make dev`、`make dev-seed`、`make frontend-dev`、`make frontend-test`、`make backend-dev`）。

## 可用命令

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

请将前端本地配置写入 `frontend/.env`，不要提交真实密钥：

- `VITE_GOOGLE_MAPS_API_KEY`：结账页地址自动补全所需的 Google Maps Key。
- `VITE_STRIPE_PUB_KEY`：Stripe 公钥。

完整模板见 [`frontend/.env.example`](frontend/.env.example)。接口和 Context 的约定见 [`docs/UI_INTERFACE_SPEC.md`](docs/UI_INTERFACE_SPEC.md)。

## 目录结构

```text
3at/
├── frontend/                 React + TypeScript + Vite 前端工程
│   ├── public/               静态公共资源
│   └── src/
│       ├── api/              后端 API 客户端与请求封装
│       ├── assets/           图片与 SVG 等静态资源
│       ├── components/       布局、导航、路由守卫与可复用业务组件
│       ├── contexts/         用户、商品、购物车、收藏夹全局状态
│       ├── pages/            按路由划分的页面组件
│       ├── types/            前端 TypeScript 类型定义
│       ├── App.tsx           路由及 Context Provider 组合
│       └── index.tsx         应用入口与全局样式
├── backend/                  Gin + GORM 后端服务、模型与路由
│   ├── cmd/                  CLI 入口（server / db）
│   ├── docs/                 后端架构与 Swagger 文档
│   └── internal/             领域模型、DAO、Service、Handler、Router
├── docs/                     项目级规范与整改文档
└── Makefile                  根目录快捷命令
```

## 后端说明

当前前端通过 Vite 代理访问仓库内的 [`backend/`](backend/)。用户、商品、分类、Session 校验、购物车、收藏夹和订单查询/创建接口已经按统一契约接入；请求统一通过 [`frontend/src/api/`](frontend/src/api/) 和 Cookie Session 处理，订单金额已由服务端按真实商品价格和库存重新计算。前端代理地址保持 `/api` → `http://127.0.0.1:8080`，支付服务代理保持 `/create-payment-intent` → `http://localhost:4242`。
