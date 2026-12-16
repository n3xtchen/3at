import apiClient from './client';
import type { CreateOrderRequest, OrderDto, OrderQuoteRequest, OrderQuoteResponse } from '../types/api';

export const ordersApi = {
  create: (request: CreateOrderRequest) => apiClient.post('/orders', request),
  quote: (request: OrderQuoteRequest) => apiClient.post<OrderQuoteResponse>('/orders/quote', request),
  list: () => apiClient.get<OrderDto[]>('/orders'),
  detail: (orderId: number) => apiClient.get<OrderDto>(`/orders/${orderId}`),
};
