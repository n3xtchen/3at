import apiClient from './client';

export const cartApi = {
  list: () => apiClient.get('/carts/list'),
  add: (productId: number, quantity: number) => apiClient.post('/carts/create', {
    product_id: productId,
    quantity,
  }),
  update: (itemId: number, quantity: number) => apiClient.post('/carts/update', {
    item_id: itemId,
    quantity,
  }),
  remove: (itemId: number) => apiClient.post('/carts/delete', { item_id: itemId }),
};
