import { createContext, ReactNode, useEffect, useState } from "react";
import { authApi } from "../api/auth";
import { cartApi } from "../api/cart";
import { ordersApi } from "../api/orders";
import type { AddCartItemRequest, CartModifierDto, SessionUser } from "../types/api";
import { resolveDemoImageSrc } from "../utils/imageFallback";

export interface CartItem {
  id: number;
  product_id: number;
  variant_id: number;
  item_code: string;
  name: string;
  title: string;
  variant_name: string;
  img_path: string;
  options_hash: string;
  selected_modifiers: CartModifierDto[];
  special_instructions: string;
  base_price_cents: number;
  modifiers_price_cents: number;
  unit_price_cents: number;
  num: number;
  subtotal_cents: number;
}

interface CartResponse {
  items: CartItem[];
  total_quantity: number;
  subtotal_cents: number;
}

export const cartContext = createContext<any>({});

function normalizeCartItem(item: any): CartItem {
  const qty = Number(item.quantity ?? item.num ?? 0);
  const unitCents = Number(item.unit_price_cents ?? 0);
  const subtotalCents = Number(item.subtotal_cents ?? unitCents * qty);
  return {
    id: Number(item.id),
    product_id: Number(item.product_id ?? item.productId ?? 0),
    variant_id: Number(item.variant_id ?? 0),
    item_code: item.item_code ?? "",
    name: item.product_name ?? item.name ?? item.title ?? "",
    title: item.product_name ?? item.title ?? item.name ?? "",
    variant_name: item.variant_name ?? "",
    img_path: resolveDemoImageSrc(item.image_url ?? item.img_path ?? ""),
    options_hash: item.options_hash ?? "",
    selected_modifiers: Array.isArray(item.selected_modifiers) ? item.selected_modifiers : [],
    special_instructions: item.special_instructions ?? "",
    base_price_cents: Number(item.base_price_cents ?? unitCents),
    modifiers_price_cents: Number(item.modifiers_price_cents ?? 0),
    unit_price_cents: unitCents,
    num: qty,
    subtotal_cents: subtotalCents,
  };
}

function parseCartResponse(payload: any): CartResponse {
  const rawItems = Array.isArray(payload)
    ? payload
    : payload?.items ?? payload?.data?.items ?? [];
  const items: CartItem[] = rawItems.map(normalizeCartItem);
  return {
    items,
    total_quantity: Number(
      payload?.total_quantity ?? items.reduce((total, item) => total + item.num, 0)
    ),
    subtotal_cents: Number(
      payload?.subtotal_cents ?? items.reduce((total, item) => total + item.subtotal_cents, 0)
    ),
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
  const [cartSubtotalCents, setCartSubtotalCents] = useState(0);
  const [cartId] = useState<number | null>(null);

  async function ensureSession(): Promise<SessionUser> {
    if (userData) {
      return userData;
    }
    const { data } = await authApi.guest();
    onGuestSession?.(data.user);
    return data.user;
  }

  async function addToCart(request: AddCartItemRequest) {
    await ensureSession();
    const response = await cartApi.add(request);
    await getLoggedUserCart(true);
    return response;
  }

  async function getLoggedUserCart(forceSession = false) {
    if (!userData && !forceSession) {
      setCartItems([]);
      setNumOfCartItems(0);
      setCartSubtotalCents(0);
      return null;
    }

    const response = await cartApi.list();
    const cart = parseCartResponse(response.data);
    setCartItems(cart.items);
    setNumOfCartItems(cart.total_quantity);
    setCartSubtotalCents(cart.subtotal_cents);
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
    throw new Error("Please use Checkout or OnlinePay page");
  }

  async function cashOrder(shippingAddress: {
    name?: string;
    details: string;
    phone: string;
    city: string;
  }) {
    const activeUser = await ensureSession();
    const orderItems = cartItems.map((item) => ({
      variant_id: item.variant_id,
      quantity: item.num,
      selected_modifiers: item.selected_modifiers.map((m) => ({
        group_id: m.group_id,
        option_id: m.option_id,
      })),
      special_instructions: item.special_instructions,
    }));

    return ordersApi.create({
      address: {
        name: shippingAddress.name?.trim() || (activeUser.is_guest ? "Guest" : activeUser.username),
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
      setCartSubtotalCents(0);
      return;
    }
    getLoggedUserCart().catch(() => undefined);
  }, [userData]);

  return (
    <cartContext.Provider
      value={{
        cartItems,
        setCartItems,
        numOfCartItems,
        setNumOfCartItems,
        cartSubtotalCents,
        addToCart,
        getLoggedUserCart,
        deleteItem,
        updateItem,
        payOnline,
        cashOrder,
        getUserOrders,
        ensureSession,
        cartId,
        url,
      }}
    >
      {children}
    </cartContext.Provider>
  );
}
