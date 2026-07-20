import apiClient from './client';
import type { CategoryDto, ProductDto } from '../types/api';

export const productsApi = {
  listCategories: () => apiClient.get<CategoryDto[]>('/category/list'),
  listProducts: (categoryId?: number) => apiClient.get<ProductDto[]>('/product/list', {
    params: categoryId ? { category_id: categoryId } : undefined,
  }),
  getProduct: (productId: string | number) => apiClient.get<ProductDto>(`/products/${productId}`),
};
