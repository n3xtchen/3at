# 3at

基于 React、TypeScript、Vite、Bootstrap 和 Gin 的 FreshCart 全栈电商项目。前端位于仓库根目录，后端整合在 `backend/gin-3at/`。商品、用户、购物车和收藏夹状态由前端 Context 管理，页面通过 React Router 的 hash 路由组织。

## 快速开始

```bash
npm install
cp .env.example .env
npm run dev
```

默认开发服务器为 `http://localhost:5173`。Vite 会把 `/api` 请求代理到 `http://127.0.0.1:8080`。

## 可用命令

前端命令：

| 命令 | 作用 |
| --- | --- |
| `npm run dev` | 启动 Vite 开发服务器 |
| `npm run build` | 构建生产文件到 `build/` |
| `npm run test:run` | 执行一次测试 |
| `npm test` | 监听模式运行测试 |
| `npm run typecheck` | 执行 TypeScript 检查 |
| `npm audit` | 检查依赖安全问题 |

后端命令：

```bash
cd backend/gin-3at
go mod download
go test ./...
go run ./cmd/db
go run ./cmd/server
```

后端默认监听 `http://127.0.0.1:8080`。首次运行请根据 `backend/gin-3at/.env.example` 创建 `backend/gin-3at/.env`，并配置 MySQL、Redis 和 `APP_SECRET`。首次启动或模型变更后先执行 `go run ./cmd/db`，创建购物车和收藏夹表，再执行 `go run ./cmd/server`。

## 环境变量

请将本地配置写入 `.env`，不要提交真实密钥：

- `VITE_GOOGLE_MAPS_API_KEY`：结账页地址自动补全所需的 Google Maps Key。
- `VITE_STRIPE_PUB_KEY`：Stripe 公钥。

完整模板见 [`.env.example`](.env.example)。接口和 Context 的约定见 [`UI_INTERFACE_SPEC.md`](UI_INTERFACE_SPEC.md)。

## 目录结构

```text
backend/
└── gin-3at/          Gin 后端、数据库模型、服务和 API 路由
src/
├── Components/       页面和可复用 UI 组件，按业务功能划分
├── Context/          用户、商品、购物车、收藏夹等全局状态
├── assets/           图片和 SVG 等静态资源
├── App.tsx           路由及 Context Provider 组合
├── index.tsx         应用入口和全局样式
└── setupTests.ts     Vitest/JSDOM 测试环境
```

## 后端说明

当前前端通过 Vite 代理访问仓库内的 `backend/gin-3at`。用户、商品、分类、Session 校验、购物车、收藏夹和订单查询/创建接口已经按统一契约接入；请求统一通过 `src/api/` 和 Cookie Session 处理，订单金额已由服务端按真实商品价格和库存重新计算，在线支付仍在整改中。前端代理地址保持 `/api` → `http://127.0.0.1:8080`，支付服务代理保持 `/create-payment-intent` → `http://localhost:4242`。
