import axios from "axios";
import { createContext, ReactNode, useEffect, useState } from "react";

export interface CartItem {
  id: number;
  product_id: number;
  name: string;
  title: string;
  img_path: string;
  price: number;
  num: number;
  subtotal?: number;
}

interface CartResponse {
  items: CartItem[];
  total_quantity: number;
  total_amount: number;
}

export const cartContext = createContext<any>({});

const sessionConfig = { withCredentials: true };

function normalizeCartItem(item: any): CartItem {
  return {
    id: Number(item.id),
    product_id: Number(item.product_id ?? item.productId ?? item.id),
    name: item.name ?? item.title ?? "",
    title: item.title ?? item.name ?? "",
    img_path: item.img_path ?? item.image_url ?? item.imagePath ?? "",
    price: Number(item.price ?? 0),
    num: Number(item.num ?? item.quantity ?? 0),
    subtotal: Number(item.subtotal ?? 0),
  };
}

function parseCartResponse(payload: any): CartResponse {
  const rawItems = Array.isArray(payload)
    ? payload
    : payload?.items ?? payload?.data?.items ?? payload?.data?.item ?? [];
  const items = rawItems.map(normalizeCartItem);
  return {
    items,
    total_quantity: Number(payload?.total_quantity ?? payload?.data?.total_quantity ?? payload?.data?.total ?? items.reduce((total: number, item: CartItem) => total + item.num, 0)),
    total_amount: Number(payload?.total_amount ?? payload?.data?.total_amount ?? items.reduce((total: number, item: CartItem) => total + item.price * item.num, 0)),
  };
}

export function CartContextProvider({ children, userData }: { children: ReactNode; userData?: string | null }) {
  const [url] = useState(window.location.origin);
  const [numOfCartItems, setNumOfCartItems] = useState(0);
  const [cartItems, setCartItems] = useState<CartItem[]>([]);
  const [cartId] = useState<number | null>(null);

  async function addToCart(productId: number, num = 1) {
    const response = await axios.post(`/api/v1/carts/create`, {
      product_id: productId,
      quantity: num,
    }, sessionConfig);
    await getLoggedUserCart();
    return response;
  }

  async function getLoggedUserCart() {
    if (!localStorage.getItem("access_token")) {
      setCartItems([]);
      setNumOfCartItems(0);
      return null;
    }

    const response = await axios.get(`/api/v1/carts/list`, sessionConfig);
    const cart = parseCartResponse(response.data);
    setCartItems(cart.items);
    setNumOfCartItems(cart.total_quantity);
    return response;
  }

  async function deleteItem(id: number) {
    const response = await axios.post(`/api/v1/carts/delete`, {
      item_id: id,
    }, sessionConfig);
    await getLoggedUserCart();
    return response;
  }

  async function updateItem(id: number, num: number) {
    if (num <= 0) {
      return deleteItem(id);
    }
    const response = await axios.post(`/api/v1/carts/update`, {
      item_id: id,
      quantity: num,
    }, sessionConfig);
    await getLoggedUserCart();
    return response;
  }

  async function payOnline() {
    throw new Error("gin-3at 尚未提供在线支付接口");
  }

  async function cashOrder(shippingAddress: { details: string; phone: string; city: string }) {
    const orderItems = cartItems.map((item) => ({
      product_id: item.product_id,
      quantity: item.num,
      price: item.price,
    }));
    const amount = orderItems.reduce((total, item) => total + item.price * item.quantity, 0);

    return axios.post('/api/v1/orders', {
      amount,
      address: {
        name: localStorage.getItem('user_name') || 'Guest',
        phone: shippingAddress.phone,
        address: `${shippingAddress.details}, ${shippingAddress.city}`,
      },
      order_items: orderItems,
    }, sessionConfig);
  }

  async function getUserOrders() {
    return axios.get('/api/v1/orders', sessionConfig);
  }

  useEffect(() => {
    if (!userData) {
      setCartItems([]);
      setNumOfCartItems(0);
      return;
    }
    getLoggedUserCart().catch(() => undefined);
  }, [userData]);

  return <cartContext.Provider value={{
    cartItems, setCartItems, numOfCartItems, setNumOfCartItems,
    addToCart, getLoggedUserCart, deleteItem, updateItem,
    payOnline, cashOrder, getUserOrders, cartId, url,
  }}>
    {children}
  </cartContext.Provider>;
}
