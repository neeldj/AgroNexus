import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/api/auth': {
        target: 'http://127.0.0.1:8001',
        changeOrigin: true,
      },
      '/api/customer': {
        target: 'http://127.0.0.1:8004',
        changeOrigin: true,
      },
      '/api/underwriter': {
        target: 'http://127.0.0.1:8004',
        changeOrigin: true,
      },
      '/api/analytics': {
        target: 'http://127.0.0.1:8082',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/analytics/, '/api'),
        configure: (proxy, options) => {
          proxy.on('proxyReq', (proxyReq, req, res) => {
            console.log('Sending Request to the Target:', proxyReq.method, proxyReq.path);
          });
          proxy.on('proxyRes', (proxyRes, req, res) => {
            console.log('Received Response from the Target:', proxyRes.statusCode);
          });
          proxy.on('error', (err, req, res) => {
            console.log('Proxy Error:', err);
          });
        }
      },
      '/api/gis': {
        target: 'http://127.0.0.1:8083',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/gis/, '/api'),
      },
      '/api/reports': {
        target: 'http://127.0.0.1:8083',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/reports/, '/api/reports'),
      },
      '/reports': {
        target: 'http://127.0.0.1:8004',
        changeOrigin: true,
      },
    },
  },
});
