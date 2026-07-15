# Nginx reverse proxy for AgriSompo

This folder contains a reverse-proxy configuration that routes:

- `/` → the frontend dev server on port `3000`
- `/api/auth/` → the auth service on port `8001`
- `/api/customer/` → the customer service on port `8004`
- `/api/analytics/` → the analytics service on port `8082`
- `/api/gis/` → the GIS service on port `8083`
- `/reports/` → the customer service report files

## Start Nginx (Windows PowerShell)

```powershell
powershell -ExecutionPolicy Bypass -File .\nginx\start-nginx.ps1
```

## Stop Nginx

```powershell
powershell -ExecutionPolicy Bypass -File .\nginx\stop-nginx.ps1
```

## Test configuration

If your Nginx binary is installed:

```powershell
nginx -t -c .\nginx\nginx.conf -p .\nginx
```
