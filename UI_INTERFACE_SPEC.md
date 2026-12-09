# UI 接口规范

## 概述

本应用使用 **React Context API** 来管理全局状态和 API 交互。这种架构确保了关键数据（用户、购物车、收藏夹和商品）可以在整个组件树中访问，而无需通过层层传递属性（prop drilling）。

页面状态由 Context 管理，接口请求统一通过 `src/api/` 模块和共享 `apiClient` 处理。开发环境中的 `/api` 请求由 Vite 代理到同级目录的 `gin-3at`（默认 `http://127.0.0.1:8080`）。`gin-3at` 使用 Cookie Session，不返回前端 JWT。

---

## 1. 用户上下文 (`UserContext`)

管理用户身份验证、会话状态及个人资料信息。

### 状态/数据
| 名称 | 类型 | 描述 |
| :--- | :--- | :--- |
| `isLoading` | `boolean` | 表示身份验证操作（登录/注册）是否正在进行中。 |
| `errorMsg` | `string` | 存储身份验证过程中从后端返回的错误信息。 |

### 方法
| 方法 | 参数 | 描述 |
| :--- | :--- | :--- |
| `handleLogin` | `{values, saveUserData, navigate}` | 通过统一 `authApi.login` 执行登录。登录态由 `gin-3at` 的 Cookie Session 维护，前端仅保存内存中的用户展示状态。 |
| `handleRegister` | `{values, navigate}` | 通过 `POST /api/v1/users/register` 注册新用户。 |

---

## 2. 购物车上下文 (`CartContext`)

管理购物车内容以及结账/支付流程。

### 接口定义

#### `CartItem`
| 属性 | 类型 | 描述 |
| :--- | :--- | :--- |
| `id` | `number` | 购物车条目的唯一标识符。 |
| `name` | `string` | 商品名称。 |
| `title` | `string` | 商品标题。 |
| `img_path` | `string` | 商品图片的 URL。 |
| `price` | `number` | 商品单价。 |
| `num` | `number` | 购物车中的商品数量。 |

### 状态/数据
| 名称 | 类型 | 描述 |
| :--- | :--- | :--- |
| `cartItems` | `CartItem[]` | 当前用户购物车中的商品列表。 |
| `numOfCartItems` | `number` | 购物车内商品的总数（用于 UI 徽标显示）。 |
| `url` | `string` | 页面原始 URL，用于在线支付时的跳转。 |

### 方法
| 方法 | 参数 | 描述 |
| :--- | :--- | :--- |
| `addToCart` | `productId: number, num: number` | 通过 `POST /api/v1/carts/create` 添加商品；用户身份从 Cookie Session 获取。重复商品会累加数量。 |
| `getLoggedUserCart` | 无 | 通过 `GET /api/v1/carts/list` 获取当前用户的持久化购物车。 |
| `deleteItem` | `id: number` | 通过 `POST /api/v1/carts/delete` 删除当前用户的购物车项。 |
| `updateItem` | `id: number, num: number` | 通过 `POST /api/v1/carts/update` 更新数量；数量小于等于 0 时删除。 |
| `payOnline` | 无 | 已迁移至 `paymentsApi.createIntent` / `paymentsApi.cancel` 两步在线支付流程。 |
| `cashOrder` | `shippingAddress: {details, phone, city}` | 通过 `POST /api/v1/orders` 下达货到付款订单；前端只提交地址、商品 ID 和数量，价格、金额、库存和购物车清理由后端事务处理。 |
| `getUserOrders` | 无 | 通过 `GET /api/v1/orders` 获取当前 Session 用户的订单。 |

### 2.1 在线支付接口 (`src/api/payments.ts`)

| 接口 | 方法 | 描述 |
| :--- | :--- | :--- |
| `/api/v1/payments/create-intent` | `POST` | 提交收货地址与商品列表，后端重算金额、扣减库存创建待支付订单并生成 Stripe PaymentIntent，返回 `order_id` 与 `client_secret`（未配置 Stripe 密钥时返回 `503`）。 |
| `/api/v1/payments/:id/cancel` | `POST` | 校验当前登录 `buyer_id` 后取消未支付订单、取消 PaymentIntent 并回滚库存。 |
| `/api/v1/webhooks/stripe` | `POST` | 公开 Webhook 端点，校验 `Stripe-Signature` 后幂等处理 `payment_intent.succeeded`、`payment_intent.canceled` 与 `payment_intent.payment_failed`。 |

---

## 3. 收藏夹上下文 (`WishListContext`)

管理用户的“收藏”或“愿望单”项目。

### 状态/数据
| 名称 | 类型 | 描述 |
| :--- | :--- | :--- |
| `wishItems` | `FavoriteItem[]` | 收藏夹中保存的商品项目列表。 |
| `likedProducts` | `number[]` | 当前已收藏的商品 ID 数组（用于 UI 心形图标状态）。 |
| `numOfWishListItems` | `number` | 收藏夹内项目的总数。 |

### 方法
| 方法 | 参数 | 描述 |
| :--- | :--- | :--- |
| `getLoggedUserWishList` | 无 | 通过 `GET /api/v1/favorites/list` 获取当前 Session 用户的收藏列表。 |
| `addToWishList` | `product_id: number` | 通过 `POST /api/v1/favorites/create` 收藏商品；重复请求幂等。 |
| `deleteFromWishList` | `product_id: number` | 通过 `POST /api/v1/favorites/delete` 取消当前用户的收藏。 |

---

### 3.1 收藏接口响应

```json
{
  "items": [
    {
      "id": 1,
      "favorite_id": 10,
      "product_id": 1,
      "name": "Smartphone X",
      "title": "Smartphone X",
      "price": 699.99,
      "img_path": "https://example.com/image.jpg"
    }
  ],
  "total": 1
}
```

用户 ID、卖家 ID 和 `boss_id` 不由前端提交或决定。

## 4. 商品上下文 (`ProductContext`)

管理商品目录、分类以及单个商品的详细信息。

### 接口定义

#### `Category`
| 属性 | 类型 | 描述 |
| :--- | :--- | :--- |
| `id` | `number` | 分类的唯一标识符。 |
| `category_name` | `string` | 分类的显示名称。 |

#### `Product`
| 属性 | 类型 | 描述 |
| :--- | :--- | :--- |
| `id` | `number` | 商品的唯一标识符。 |
| `boss_id` | `number` | 所有者/卖家 ID。 |
| `category_id` | `number` | 商品所属的分类 ID。 |
| `category` | `Category` | 分类对象。 |
| `name` | `string` | 商品名称。 |
| `title` | `string` | 商品标题/展示名称。 |
| `price` | `number` | 商品价格。 |
| `img_path` | `string` | 商品图片的 URL。 |
| `ratingsAverage` | `number` | 平均用户评分。 |

### 状态/数据
| 名称 | 类型 | 描述 |
| :--- | :--- | :--- |
| `categories` | `Category[]` | 所有可用的商品分类。 |
| `products` | `Product[]` | 所有可用的商品。 |
| `categoryProducts` | `Product[] \| null` | 按特定分类过滤后的商品列表。 |
| `productInfo` | `any` | 当前选中的单个商品的详细信息。 |

### 方法
| 方法 | 参数 | 描述 |
| :--- | :--- | :--- |
| `getCategories` | 无 | 通过 `GET /api/v1/category/list` 获取分类列表。 |
| `getProducts` | 无 | 通过 `GET /api/v1/product/list` 获取完整商品列表。 |
| `getCategoryProducts`| `id: number` | 通过 `GET /api/v1/product/list?category_id={id}` 获取特定分类下的商品。 |
| `getProductDetails` | `id: string` | 通过 `GET /api/v1/products/{id}` 获取单个商品的详细信息。 |
