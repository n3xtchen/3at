import { createContext, ReactNode, useEffect, useMemo, useState } from 'react';
import { authApi } from '../api/auth';
import { cartApi } from '../api/cart';
import { ordersApi } from '../api/orders';
import { storeApi } from '../api/store';
import type {
  AddCartItemRequest,
  CartModifierDto,
  OrderQuoteResponse,
  ServiceType,
  SessionUser,
  StoreInfoDto,
} from '../types/api';
import { resolveDemoImageSrc } from '../utils/imageFallback';
import {
  calculateEstimatedTaxCents,
  DEFAULT_DELIVERY_FEE_CENTS,
  DEFAULT_MIN_DELIVERY_SUBTOTAL_CENTS,
  NJ_SALES_TAX_RATE,
  type FulfillmentMode,
} from '../utils/menuRules';
import { generateScheduleSlots } from '../utils/schedule';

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
  schedule_key?: string | null;
  is_orderable: boolean;
  unavailable_reason?: string;
}

interface CartResponse {
  items: CartItem[];
  total_quantity: number;
  subtotal_cents: number;
}

export function findDirectCartItemInList(
  items: CartItem[],
  productId: number,
  variantId: number,
  expectedFixedOptionIds: number[] = []
): CartItem | undefined {
  const expectedSorted = [...expectedFixedOptionIds].sort((a, b) => a - b);
  return items.find((item) => {
    if (
      item.product_id !== productId ||
      item.variant_id !== variantId ||
      item.special_instructions
    ) {
      return false;
    }
    if (item.selected_modifiers.length !== expectedSorted.length) {
      return false;
    }
    if (expectedSorted.length === 0) {
      return true;
    }
    const actualSorted = item.selected_modifiers
      .map((m) => m.option_id)
      .sort((a, b) => a - b);
    return expectedSorted.every((id, idx) => actualSorted[idx] === id);
  });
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
    item_code: item.item_code ?? '',
    name: item.product_name ?? item.name ?? item.title ?? '',
    title: item.product_name ?? item.title ?? item.name ?? '',
    variant_name: item.variant_name ?? '',
    img_path: resolveDemoImageSrc(item.image_url ?? item.img_path ?? ''),
    options_hash: item.options_hash ?? '',
    selected_modifiers: Array.isArray(item.selected_modifiers) ? item.selected_modifiers : [],
    special_instructions: item.special_instructions ?? '',
    base_price_cents: Number(item.base_price_cents ?? unitCents),
    modifiers_price_cents: Number(item.modifiers_price_cents ?? 0),
    unit_price_cents: unitCents,
    num: qty,
    subtotal_cents: subtotalCents,
    schedule_key: item.schedule_key ?? null,
    is_orderable: item.is_orderable !== undefined ? Boolean(item.is_orderable) : true,
    unavailable_reason: item.unavailable_reason || undefined,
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

  const [serviceType, setServiceType] = useState<ServiceType>('pickup');
  const [fulfillmentMode, setFulfillmentModeState] = useState<FulfillmentMode>('asap');
  const [scheduledAt, setScheduledAt] = useState<string>('');
  const [tipCents, setTipCents] = useState<number>(0);
  const [storeInfo, setStoreInfo] = useState<StoreInfoDto | null>(null);
  const [quote, setQuote] = useState<OrderQuoteResponse | null>(null);

  // 拉取门店状态（营业状态、时区、午市窗口、配送费、起送价、地址、电话）
  useEffect(() => {
    let mounted = true;
    storeApi
      .getInfo()
      .then(({ data }) => {
        if (mounted && data) {
          setStoreInfo(data);
        }
      })
      .catch(() => undefined);
    return () => {
      mounted = false;
    };
  }, []);

  // 门店打烊时自动切到 Schedule 并默认选中首个可用营业时间槽
  useEffect(() => {
    if (storeInfo?.is_open === false) {
      setFulfillmentModeState('schedule');
      const slots = generateScheduleSlots(new Date(), storeInfo);
      setScheduledAt((prev) => {
        if (prev && slots.some((s) => s.value === prev)) {
          return prev;
        }
        return slots[0]?.value || '';
      });
    }
  }, [storeInfo]);

  function setFulfillmentMode(nextMode: FulfillmentMode) {
    const resolvedMode: FulfillmentMode =
      storeInfo?.is_open === false && nextMode === 'asap' ? 'schedule' : nextMode;
    setFulfillmentModeState(resolvedMode);
    if (resolvedMode === 'schedule') {
      const slots = generateScheduleSlots(new Date(), storeInfo);
      if (!scheduledAt || !slots.some((s) => s.value === scheduledAt)) {
        if (slots.length > 0) {
          setScheduledAt(slots[0].value);
        }
      }
    }
  }

  const taxRate = storeInfo?.tax_rate ?? NJ_SALES_TAX_RATE;
  const configuredDeliveryFeeCents = storeInfo?.delivery_fee_cents ?? DEFAULT_DELIVERY_FEE_CENTS;
  const minDeliverySubtotalCents =
    storeInfo?.min_delivery_subtotal_cents ?? DEFAULT_MIN_DELIVERY_SUBTOTAL_CENTS;

  // 本地兜底报价（与后端口径完全一致），后端 /orders/quote 返回后优先使用后端结果
  const fallbackQuote = useMemo<OrderQuoteResponse>(() => {
    const isDelivery = serviceType === 'delivery';
    const deliveryFee = isDelivery && cartSubtotalCents > 0 ? configuredDeliveryFeeCents : 0;
    const tax = calculateEstimatedTaxCents(cartSubtotalCents, taxRate);
    const meetsMin = !isDelivery || cartSubtotalCents >= minDeliverySubtotalCents;
    const amountToMin =
      isDelivery && cartSubtotalCents < minDeliverySubtotalCents
        ? minDeliverySubtotalCents - cartSubtotalCents
        : 0;
    return {
      service_type: serviceType,
      is_delivery: isDelivery,
      fulfillment_mode: fulfillmentMode,
      scheduled_at: fulfillmentMode === 'schedule' && scheduledAt ? scheduledAt : undefined,
      subtotal_cents: cartSubtotalCents,
      tax_cents: tax,
      delivery_fee_cents: deliveryFee,
      tip_cents: tipCents,
      total_cents: cartSubtotalCents + tax + deliveryFee + tipCents,
      min_delivery_subtotal_cents: minDeliverySubtotalCents,
      meets_delivery_minimum: meetsMin,
      amount_to_delivery_minimum_cents: amountToMin,
    };
  }, [
    serviceType,
    fulfillmentMode,
    scheduledAt,
    cartSubtotalCents,
    configuredDeliveryFeeCents,
    minDeliverySubtotalCents,
    taxRate,
    tipCents,
  ]);

  // 调用后端 POST /api/v1/orders/quote 统一算价
  useEffect(() => {
    if (cartItems.length === 0) {
      setQuote(null);
      return;
    }
    let cancelled = false;
    ordersApi
      .quote({
        service_type: serviceType,
        is_delivery: serviceType === 'delivery',
        fulfillment_mode: fulfillmentMode,
        scheduled_at: fulfillmentMode === 'schedule' && scheduledAt ? scheduledAt : undefined,
        tip_cents: tipCents,
        order_items: cartItems.map((item) => ({
          variant_id: item.variant_id,
          quantity: item.num,
          selected_modifiers: (item.selected_modifiers || []).map((m) => ({
            group_id: m.group_id,
            option_id: m.option_id,
          })),
          special_instructions: item.special_instructions,
        })),
      })
      .then(({ data }) => {
        if (!cancelled && data) {
          setQuote(data);
        }
      })
      .catch(() => {
        if (!cancelled) {
          setQuote(null);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [cartItems, serviceType, fulfillmentMode, scheduledAt, tipCents]);

  const effectiveQuote = cartItems.length > 0 && quote ? quote : fallbackQuote;
  const cartTaxCents = effectiveQuote.tax_cents;
  const cartDeliveryFeeCents = effectiveQuote.delivery_fee_cents;
  const cartTotalWithTaxCents = effectiveQuote.total_cents;

  async function ensureSession(): Promise<SessionUser> {
    if (userData) {
      return userData;
    }
    const { data } = await authApi.guest();
    onGuestSession?.(data.user);
    return data.user;
  }

  async function getLoggedUserCart(
    forceSession = false,
    overrideMode?: FulfillmentMode,
    overrideScheduledAt?: string
  ) {
    if (!userData && !forceSession) {
      setCartItems([]);
      setNumOfCartItems(0);
      setCartSubtotalCents(0);
      return null;
    }

    const activeMode = overrideMode ?? fulfillmentMode;
    const activeScheduled = overrideScheduledAt ?? scheduledAt;
    const params =
      activeMode === 'schedule' && activeScheduled
        ? { fulfillment_mode: activeMode, scheduled_at: activeScheduled }
        : { fulfillment_mode: activeMode };

    const response = await cartApi.list(params);
    const cart = parseCartResponse(response.data);
    setCartItems(cart.items);
    setNumOfCartItems(cart.total_quantity);
    setCartSubtotalCents(cart.subtotal_cents);
    return response;
  }

  async function addToCart(request: AddCartItemRequest) {
    await ensureSession();
    const response = await cartApi.add(request);
    await getLoggedUserCart(true);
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

  async function clearCart() {
    if (cartItems.length === 0) {
      return;
    }
    try {
      await cartApi.clear();
    } catch {
      await Promise.allSettled(cartItems.map((item) => cartApi.remove(item.id)));
    }
    setCartItems([]);
    setNumOfCartItems(0);
    setCartSubtotalCents(0);
    setQuote(null);
  }

  function getProductCartQty(productId: number): number {
    return cartItems
      .filter((item) => item.product_id === productId)
      .reduce((sum, item) => sum + item.num, 0);
  }

  function findDirectCartItem(
    productId: number,
    variantId: number,
    expectedFixedOptionIds: number[] = []
  ): CartItem | undefined {
    return findDirectCartItemInList(cartItems, productId, variantId, expectedFixedOptionIds);
  }

  async function payOnline() {
    throw new Error('Please use Checkout page');
  }

  async function cashOrder(shippingAddress: {
    name?: string;
    details?: string;
    phone: string;
    city?: string;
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

    const isDelivery = serviceType === 'delivery';
    const fullAddress = isDelivery
      ? [shippingAddress.details?.trim(), shippingAddress.city?.trim()].filter(Boolean).join(', ')
      : '';

    return ordersApi.create({
      address: {
        name:
          shippingAddress.name?.trim() ||
          (activeUser.is_guest ? 'Guest' : activeUser.username),
        phone: shippingAddress.phone,
        address: fullAddress,
      },
      order_items: orderItems,
      service_type: serviceType,
      is_delivery: isDelivery,
      tip_cents: tipCents,
      fulfillment_mode: fulfillmentMode,
      scheduled_at:
        fulfillmentMode === 'schedule' && scheduledAt
          ? new Date(scheduledAt).toISOString()
          : undefined,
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
      setQuote(null);
      return;
    }
    getLoggedUserCart().catch(() => undefined);
  }, [userData, fulfillmentMode, scheduledAt]);

  return (
    <cartContext.Provider
      value={{
        cartItems,
        setCartItems,
        numOfCartItems,
        setNumOfCartItems,
        cartSubtotalCents,
        cartTaxCents,
        cartDeliveryFeeCents,
        cartTotalWithTaxCents,
        serviceType,
        setServiceType,
        fulfillmentMode,
        setFulfillmentMode,
        scheduledAt,
        setScheduledAt,
        tipCents,
        setTipCents,
        storeInfo,
        quote: effectiveQuote,
        addToCart,
        getLoggedUserCart,
        deleteItem,
        updateItem,
        clearCart,
        getProductCartQty,
        findDirectCartItem,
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
