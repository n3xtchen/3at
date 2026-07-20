import apiClient from './client';

export const favoritesApi = {
  list: () => apiClient.get('/favorites/list'),
  add: (productId: number) => apiClient.post('/favorites/create', { product_id: productId }),
  remove: (productId: number) => apiClient.post('/favorites/delete', { product_id: productId }),
};
