import { apiClient } from './apiClient';
import type { LoginResponse, TokenPair } from '../types/auth.types';

export const authService = {
  async login(email: string, password: string) {
    const response = await apiClient.post<LoginResponse>('/login', {
      email,
      password,
    });
    return response.data;
  },

  async verifyOTP(email: string, otp: string) {
    const response = await apiClient.post<TokenPair>('/verify-otp', {
      email,
      otp,
    });
    return response.data;
  },

  async logout() {
    await apiClient.post('/logout');
  },
};
