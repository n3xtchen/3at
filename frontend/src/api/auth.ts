import apiClient from './client';
import type {
  GuestResponse,
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  SessionUser,
  UpgradeGuestRequest,
} from '../types/api';

export const authApi = {
  login: (request: LoginRequest) => apiClient.post<LoginResponse>('/users/login', request),
  register: (request: RegisterRequest) => apiClient.post('/users/register', request),
  me: () => apiClient.get<SessionUser>('/users/me'),
  logout: () => apiClient.get('/users/logout'),
  guest: () => apiClient.post<GuestResponse>('/users/guest'),
  upgradeGuest: (request: UpgradeGuestRequest) => apiClient.post<GuestResponse>('/users/guest/upgrade', request),
};
