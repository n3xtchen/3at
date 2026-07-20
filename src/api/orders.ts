import apiClient from './client';
import type { CreateOrderRequest } from '../types/api';

export const ordersApi = {
  create: (request: CreateOrderRequest) => apiClient.post('/orders', request),
  list: () => apiClient.get('/orders'),
  detail: (orderId: number) => apiClient.get(`/orders/${orderId}`),
};
