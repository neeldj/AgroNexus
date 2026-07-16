import axios from 'axios';
import { clearTokens, getAccessToken, getRefreshToken, saveTokens } from '../utils/tokenManager';

export const customerApi = axios.create({
  baseURL: '/api/customer',
  headers: {
    'Content-Type': 'application/json',
  },
});

customerApi.interceptors.request.use((config) => {
  const token = getAccessToken();
  if (token && config.headers) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

const refreshAxios = axios.create();
customerApi.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;
    const refreshToken = getRefreshToken();

    if (error.response?.status === 401 && refreshToken && !originalRequest?._retry) {
      originalRequest._retry = true;

      try {
        const response = await refreshAxios.post('/api/auth/refresh', {
          refresh_token: refreshToken,
        });
        saveTokens(response.data);
        originalRequest.headers.Authorization = `Bearer ${response.data.access_token}`;
        return customerApi(originalRequest);
      } catch (refreshError) {
        clearTokens();
        return Promise.reject(refreshError);
      }
    }

    return Promise.reject(error);
  },
);