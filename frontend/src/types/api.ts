export type ServiceType = 'pickup' | 'delivery';

export interface StoreHourRuleDto {
  days: number[];
  start: string;
  end: string;
  label: string;
}

export interface LunchWindowDto {
  days: number[];
  start: string;
  end: string;
  timezone: string;
  is_active_now: boolean;
  label: string;
}

export interface StoreInfoDto {
  name: string;
  short_name?: string;
  address: string;
  phone: string;
  timezone: string;
  is_open: boolean;
  server_time: string;
  hours: StoreHourRuleDto[];
  lunch_window: LunchWindowDto;
  pickup_prep_minutes: { min: number; max: number };
  delivery_eta_minutes: { min: number; max: number };
  delivery_fee_cents: number;
  min_delivery_subtotal_cents: number;
  tax_rate: number;
}

export interface SessionUser {
  id: number;
  username: string;
  email: string;
  is_guest?: boolean;
}

export interface GuestResponse {
  message: string;
  user: SessionUser;
}

export interface UpgradeGuestRequest {
  username: string;
  email: string;
  password: string;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  message: string;
  user: SessionUser;
}

export interface RegisterRequest {
  username: string;
  password: string;
  email: string;
}

export interface LocaleText {
  name?: string;
  title?: string;
  description?: string;
}

export type TranslationsMap = Record<string, LocaleText>;

export interface ModifierOptionDto {
  id: number;
  code: string;
  name: string;
  translations?: TranslationsMap;
  extra_price_cents: number;
  is_available: boolean;
  sort_order: number;
}

export interface ModifierGroupDto {
  id: number;
  code: string;
  title: string;
  translations?: TranslationsMap;
  min_select: number;
  max_select: number;
  selection_type: 'SINGLE_REQUIRED' | 'SINGLE_OPTIONAL' | 'MULTI' | string;
  sort_order: number;
  options: ModifierOptionDto[];
}

export interface ProductVariantDto {
  id: number;
  sku_code: string;
  name: string;
  description?: string;
  translations?: TranslationsMap;
  price_cents: number;
  stock: number | null;
  is_default: boolean;
  is_available: boolean;
  schedule_key: string | null;
  sort_order: number;
  is_orderable: boolean;
  unavailable_reason?: string;
  modifier_groups: ModifierGroupDto[];
}

export interface ProductDto {
  product_id: number;
  item_code: string;
  product_name: string;
  product_desc?: string;
  translations?: TranslationsMap;
  product_image: string;
  is_featured?: boolean;
  badge?: string;
  is_upsell?: boolean;
  is_spicy: boolean;
  is_available: boolean;
  sort_order: number;
  product_category_id: number;
  product_category_name: string;
  default_price_cents: number;
  variants: ProductVariantDto[];
}

export interface CategoryDto {
  category_id: number;
  slug: string;
  name: string;
  description?: string;
  translations?: TranslationsMap;
  section_group?: string;
  sort_order: number;
  is_active: boolean;
}

export interface CartModifierSelection {
  group_id: number;
  option_id: number;
}

export interface AddCartItemRequest {
  variant_id: number;
  quantity: number;
  selected_modifiers?: CartModifierSelection[];
  special_instructions?: string;
}

export interface CartModifierDto {
  group_id: number;
  group_code: string;
  group_title: string;
  option_id: number;
  option_name: string;
  translations?: TranslationsMap;
  extra_price_cents: number;
}

export interface CartItemDto {
  id: number;
  product_id: number;
  variant_id: number;
  item_code: string;
  product_name: string;
  variant_name: string;
  image_url: string;
  options_hash: string;
  selected_modifiers: CartModifierDto[];
  special_instructions: string;
  base_price_cents: number;
  modifiers_price_cents: number;
  unit_price_cents: number;
  quantity: number;
  subtotal_cents: number;
  schedule_key?: string | null;
  is_orderable?: boolean;
  unavailable_reason?: string;
}

export interface CartDto {
  items: CartItemDto[];
  total_quantity: number;
  subtotal_cents: number;
}

export interface FavoriteMutationRequest {
  product_id: number;
}

export interface CreateOrderItemRequest {
  variant_id: number;
  quantity: number;
  selected_modifiers?: CartModifierSelection[];
  special_instructions?: string;
}

export interface CreateOrderRequest {
  address: {
    name: string;
    phone: string;
    address: string;
  };
  order_items: CreateOrderItemRequest[];
  tip_cents?: number;
  service_type?: ServiceType;
  is_delivery?: boolean;
  fulfillment_mode?: 'asap' | 'schedule';
  scheduled_at?: string;
  remark?: string;
}

export interface OrderQuoteRequest {
  order_items: CreateOrderItemRequest[];
  tip_cents?: number;
  service_type?: ServiceType;
  is_delivery?: boolean;
  fulfillment_mode?: 'asap' | 'schedule';
  scheduled_at?: string;
}

export interface OrderQuoteResponse {
  service_type: ServiceType;
  is_delivery: boolean;
  fulfillment_mode: 'asap' | 'schedule';
  scheduled_at?: string;
  subtotal_cents: number;
  tax_cents: number;
  delivery_fee_cents: number;
  tip_cents: number;
  total_cents: number;
  min_delivery_subtotal_cents: number;
  meets_delivery_minimum: boolean;
  amount_to_delivery_minimum_cents: number;
}

export interface OrderAddressDto {
  name: string;
  phone: string;
  address: string;
}

export interface OrderModifierSnapshotDto {
  group_id: number;
  group_code: string;
  group_title: string;
  option_id: number;
  option_name: string;
  translations?: TranslationsMap;
  extra_price_cents: number;
}

export interface OrderItemDto {
  id: number;
  product_id: number;
  variant_id: number;
  item_code: string;
  product_name: string;
  variant_name: string;
  translations_snapshot?: TranslationsMap;
  selected_modifiers: OrderModifierSnapshotDto[];
  special_instructions: string;
  stock_deducted_qty: number;
  base_price_cents: number;
  modifiers_price_cents: number;
  unit_price_cents: number;
  quantity: number;
  subtotal_cents: number;
  schedule_key?: string | null;
  is_orderable?: boolean;
  unavailable_reason?: string;
}

export interface OrderDto {
  id: number;
  order_number: string;
  buyer_id?: number;
  subtotal_cents: number;
  tax_cents: number;
  delivery_fee_cents: number;
  tip_cents: number;
  total_cents: number;
  status: number;
  service_type?: ServiceType;
  is_delivery?: boolean;
  fulfillment_mode?: string;
  scheduled_at?: string;
  remark?: string;
  address?: OrderAddressDto;
  items: OrderItemDto[];
  created_at?: string;
}

export interface CreatePaymentIntentResponse {
  order_id: number;
  order_number: string;
  total_cents: number;
  client_secret: string;
}
