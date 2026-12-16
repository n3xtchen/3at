/**
 * 全站统一购物车与订单术语常量（Cart 系规范：下单前叫 Cart，下单后叫 Order）。
 * 严禁使用: Shop Cart / Shopping Cart / Your bag / Total Cart Price / Shipping: Free。
 */
export const CART_COPY = {
  iconClass: 'fa-solid fa-bag-shopping',
  title: 'Your Cart',
  navLabel: 'Cart',
  cartCount: (count: number) => `Cart (${count})`,
  viewCart: 'View Cart',
  addToCart: 'Add to Cart',
  emptyTitle: 'Your cart is empty',
  emptyHint: 'Tap + on any dish to start.',
  checkout: 'Checkout',
  clear: 'Clear',
  orderSummary: 'Order Summary',
  orders: 'Orders',
  backToMenu: '← Back to Menu',
} as const;
