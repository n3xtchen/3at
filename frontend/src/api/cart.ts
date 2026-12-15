import apiClient from './client';
import type { AddCartItemRequest, CartDto, CartItemDto } from '../types/api';

export const cartApi = {
  list: () => apiClient.get<CartDto>('/carts/list'),
  add: (request: AddCartItemRequest) => apiClient.post<CartItemDto>('/carts/create', request),
  update: (itemId: number, quantity: number) =>
    apiClient.post<CartItemDto>('/carts/update', {
      item_id: itemId,
      quantity,
    }),
  remove: (itemId: number) => apiClient.post('/carts/delete', { item_id: itemId }),
};
