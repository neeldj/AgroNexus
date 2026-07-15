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
                rewrite: function (path) { return path.replace(/^\/api\/analytics/, '/api'); },
                configure: function (proxy, options) {
                    proxy.on('proxyReq', function (proxyReq, req, res) {
                        console.log('Sending Request to the Target:', proxyReq.method, proxyReq.path);
                    });
                    proxy.on('proxyRes', function (proxyRes, req, res) {
                        console.log('Received Response from the Target:', proxyRes.statusCode);
                    });
                    proxy.on('error', function (err, req, res) {
                        console.log('Proxy Error:', err);
                    });
                }
            },
            '/api/gis': {
                target: 'http://127.0.0.1:8083',
                changeOrigin: true,
                rewrite: function (path) { return path.replace(/^\/api\/gis/, '/api'); },
            },
            '/api/reports': {
                target: 'http://127.0.0.1:8083',
                changeOrigin: true,
                rewrite: function (path) { return path.replace(/^\/api\/reports/, '/api/reports'); },
            },
            '/reports': {
                target: 'http://127.0.0.1:8004',
                changeOrigin: true,
            },
        },
        allowedHosts: [
            "acquisitions-civilization-mud-forty.trycloudflare.com",
          ],
    },
});
