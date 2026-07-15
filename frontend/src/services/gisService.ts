import axios from 'axios';
import { getAccessToken } from '../utils/tokenManager';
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


export const gisService = {
  getFields: () => gisClient.get<FieldsResponse>('/fields'),
  //getFields: () => gisClient.get<FieldData[]>('/fields'),
  getFieldsGeoJSON: () => gisClient.get('/fields/geojson'),
  generateReport: (plotId: string) =>
    gisClient.post('/reports/generate', { plot_id: plotId }),
};
