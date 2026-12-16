import apiClient from './client';
import type { StoreInfoDto } from '../types/api';

export const storeApi = {
  getInfo: () => apiClient.get<StoreInfoDto>('/store/info'),
};
