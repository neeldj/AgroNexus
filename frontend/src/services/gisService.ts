import axios from 'axios';
import { clearTokens, getAccessToken, getRefreshToken, saveTokens } from '../utils/tokenManager';
import type { FieldData, FieldsResponse } from '../types/field';

const gisClient = axios.create({
  baseURL: '/api/gis',
  headers: {
    'Content-Type': 'application/json',
  },
});

gisClient.interceptors.request.use((config) => {
  const token = getAccessToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

const refreshAxios = axios.create();
gisClient.interceptors.response.use(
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
        return gisClient(originalRequest);
      } catch (refreshError) {
        clearTokens();
        return Promise.reject(refreshError);
      }
    }

    return Promise.reject(error);
  },
);


export const gisService = {
  getFields: () => gisClient.get<FieldsResponse>('/fields'),
  //getFields: () => gisClient.get<FieldData[]>('/fields'),
  getFieldsGeoJSON: () => gisClient.get('/fields/geojson'),
  generateReport: (plotId: string) =>
    gisClient.post('/reports/generate', { plot_id: plotId }),
};
