import { createContext, ReactNode, useEffect, useState } from "react";
import { authApi } from "../api/auth";
import { cartApi } from "../api/cart";
import { ordersApi } from "../api/orders";
import type { SessionUser } from "../types/api";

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

export function CartContextProvider({
  children,
  userData,
  onGuestSession,
}: {
  children: ReactNode;
  userData: SessionUser | null;
  onGuestSession?: (user: SessionUser) => void;
}) {
  const [url] = useState(window.location.origin);
  const [numOfCartItems, setNumOfCartItems] = useState(0);
  const [cartItems, setCartItems] = useState<CartItem[]>([]);
  const [cartId] = useState<number | null>(null);

  async function ensureSession(): Promise<SessionUser> {
    if (userData) {
      return userData;
    }
    const { data } = await authApi.guest();
    onGuestSession?.(data.user);
    return data.user;
  }

  async function addToCart(productId: number, num = 1) {
    await ensureSession();
    const response = await cartApi.add(productId, num);
    await getLoggedUserCart(true);
    return response;
  }

  async function getLoggedUserCart(forceSession = false) {
    if (!userData && !forceSession) {
      setCartItems([]);
      setNumOfCartItems(0);
      return null;
    }

    const response = await cartApi.list();
    const cart = parseCartResponse(response.data);
    setCartItems(cart.items);
    setNumOfCartItems(cart.total_quantity);
    return response;
  }

  async function deleteItem(id: number) {
    const response = await cartApi.remove(id);
    await getLoggedUserCart(true);
    return response;
  }

  async function updateItem(id: number, num: number) {
    if (num <= 0) {
      return deleteItem(id);
    }
    const response = await cartApi.update(id, num);
    await getLoggedUserCart(true);
    return response;
  }

  async function payOnline() {
    throw new Error("gin-3at 尚未提供在线支付接口");
  }

  async function cashOrder(shippingAddress: { name?: string; details: string; phone: string; city: string }) {
    const activeUser = await ensureSession();
    const orderItems = cartItems.map((item) => ({
      product_id: item.product_id,
      quantity: item.num,
    }));

    return ordersApi.create({
      address: {
        name: shippingAddress.name?.trim() || (activeUser.is_guest ? 'Guest' : activeUser.username),
        phone: shippingAddress.phone,
        address: `${shippingAddress.details}, ${shippingAddress.city}`,
      },
      order_items: orderItems,
    });
  }

  async function getUserOrders() {
    if (!userData) {
      return { data: [] };
    }
    return ordersApi.list();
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
    payOnline, cashOrder, getUserOrders, ensureSession, cartId, url,
  }}>
    {children}
  </cartContext.Provider>;
}
