import apiClient from './client';
import type { LoginRequest, LoginResponse, RegisterRequest, SessionUser } from '../types/api';

export const authApi = {
  login: (request: LoginRequest) => apiClient.post<LoginResponse>('/users/login', request),
  register: (request: RegisterRequest) => apiClient.post('/users/register', request),
  me: () => apiClient.get<SessionUser>('/users/me'),
  logout: () => apiClient.get('/users/logout'),
};
