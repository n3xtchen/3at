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

export interface ProductDto {
  product_id: number;
  product_name: string;
  product_desc?: string;
  product_price: number;
  product_image: string;
  product_category_id: number;
  product_category_name: string;
}

export interface CategoryDto {
  category_id: number;
  name: string;
  description?: string;
}

export interface CartMutationRequest {
  product_id?: number;
  item_id?: number;
  quantity?: number;
}

export interface FavoriteMutationRequest {
  product_id: number;
}

export interface CreateOrderRequest {
  address: {
    name: string;
    phone: string;
    address: string;
  };
  order_items: Array<{
    product_id: number;
    quantity: number;
  }>;
}

export interface OrderAddressDto {
  name: string;
  phone: string;
  address: string;
}

export interface OrderItemDto {
  id: number;
  product_id: number;
  product_name: string;
  quantity: number;
  price: number;
  total: number;
}

export interface OrderDto {
  id: number;
  order_number: string;
  amount: number;
  status: number;
  address?: OrderAddressDto;
  items: OrderItemDto[];
  created_at?: string;
}

export interface CreatePaymentIntentResponse {
  order_id: number;
  order_number: string;
  amount: number;
  client_secret: string;
}
