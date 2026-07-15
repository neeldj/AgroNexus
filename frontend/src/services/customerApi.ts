import axios from 'axios';
import { getAccessToken } from '../utils/tokenManager';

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