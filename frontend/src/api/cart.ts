import apiClient from './client';
import type { AddCartItemRequest, CartDto, CartItemDto } from '../types/api';

export interface CartListParams {
  fulfillment_mode?: 'asap' | 'schedule';
  scheduled_at?: string;
}

export const cartApi = {
  list: (params?: CartListParams) => apiClient.get<CartDto>('/carts/list', { params }),
  add: (request: AddCartItemRequest) => apiClient.post<CartItemDto>('/carts/create', request),
  update: (itemId: number, quantity: number) =>
    apiClient.post<CartItemDto>('/carts/update', {
      item_id: itemId,
      quantity,
    }),
  remove: (itemId: number) => apiClient.post('/carts/delete', { item_id: itemId }),
  clear: () => apiClient.post('/carts/clear'),
};
