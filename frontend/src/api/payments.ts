import apiClient from './client';
import type { CreateOrderRequest, CreatePaymentIntentResponse } from '../types/api';

export const paymentsApi = {
  createIntent: (request: CreateOrderRequest) =>
    apiClient.post<CreatePaymentIntentResponse>('/payments/create-intent', request),
  cancel: (orderId: number) => apiClient.post(`/payments/${orderId}/cancel`),
  sync: (orderId: number) => apiClient.post<{ message: string }>(`/payments/${orderId}/sync`),
};
