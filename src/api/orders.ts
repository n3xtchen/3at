import apiClient from './client';
import type { CreateOrderRequest, OrderDto } from '../types/api';

export const ordersApi = {
  create: (request: CreateOrderRequest) => apiClient.post('/orders', request),
  list: () => apiClient.get<OrderDto[]>('/orders'),
  detail: (orderId: number) => apiClient.get<OrderDto>(`/orders/${orderId}`),
};
