# Phase 3B.2 — TLS & Reverse Proxy Hardening

## 1. Implementation Summary

Transform nginx from a development-only HTTP reverse proxy into a production-ready HTTPS gateway. The existing development workflow is preserved; all new functionality is additive and opt-in.

### Architecture decision

Configuration is split using `.template` files:

- **`agronexus.conf`** — HTTP server block (always loaded, backward compatible). Proxies all services on port 80.
- **`agronexus-https.conf.template`** — HTTPS server block template. Processed into `.conf` only after env var substitution. Includes TLS configuration, security headers, and all proxy locations.
- **`agronexus-http-redirect.conf.template`** — HTTP→HTTPS redirect server block template. Replaces `agronexus.conf` in production when SSL is active.
- **`security-headers.conf`** — Security header directives included by the HTTPS server block.

The `.template` extension prevents nginx from parsing raw `${VAR}` placeholders in development mode. Templates are processed into `.conf` files by `start-nginx.ps1 -UseSSL` (Windows) or by the Docker container startup command (Linux).

---

## 2. Files Modified

| File | Change |
|------|--------|
| `.env` | Added `NGINX_HTTP_PORT`, `NGINX_HTTPS_PORT`, `NGINX_SERVER_NAME`, `SSL_CERTIFICATE_PATH`, `SSL_CERTIFICATE_KEY_PATH` |
| `nginx/nginx.conf` | Added proxy timeouts, buffering, upstream keepalive, extended gzip, TLS protocols (TLSv1.2/1.3), secure ciphers, SSL session cache, `multi_accept`, `tcp_nopush`, `tcp_nodelay`, `reset_timedout_connection` |
| `nginx/conf.d/agronexus.conf` | Added `keepalive 32` to all upstreams, WebSocket headers on auth/frontend |
| `nginx/start-nginx.ps1` | Added `-UseSSL` switch, `.env` loading, template processing via PowerShell `-replace` |
| `docker-compose.yml` | Added port 443 mapping, SSL env vars, SSL volume mount, template processing in container `command` |

---

## 3. New Files

| File | Purpose |
|------|---------|
| `nginx/conf.d/agronexus-https.conf.template` | HTTPS server block template with `${VAR}` placeholders |
| `nginx/conf.d/agronexus-http-redirect.conf.template` | HTTP→HTTPS redirect template |
| `nginx/conf.d/security-headers.conf` | Security header directives |
| `nginx/ssl/.gitkeep` | Placeholder for SSL certificates directory |

---

## 4. TLS Configuration Summary

### Protocol version

```
TLSv1.2 TLSv1.3
```

TLS 1.3 is preferred when the client and server both support it. TLS 1.0 and 1.1 are disabled.

### Cipher suite

```
ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:
ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:
ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305:
DHE-RSA-AES128-GCM-SHA256:DHE-RSA-AES256-GCM-SHA384
```

Only AEAD ciphers; no RC4, 3DES, CBC-mode, or export ciphers.

### Server cipher preference

`ssl_prefer_server_ciphers off` — lets the client choose from the server's cipher list (modern stance; works well with TLSv1.3).

### Session cache

- `shared:SSL:10m` — ~40,000 sessions
- `ssl_session_timeout 10m`
- `ssl_session_tickets off` — prevents session ticket forward secrecy issues

### OCSP stapling

Enabled in the HTTPS server block to improve TLS handshake performance.

### Certificate paths

Configurable via env vars `SSL_CERTIFICATE_PATH` and `SSL_CERTIFICATE_KEY_PATH`. No hardcoded paths.

---

## 5. Security Headers Added

All headers are applied by the HTTPS server block via `include conf.d/security-headers.conf`. They do not affect HTTP-only development mode.

| Header | Value | Purpose |
|--------|-------|---------|
| `Strict-Transport-Security` | `max-age=31536000; includeSubDomains` | One-year HSTS with subdomain inclusion |
| `X-Content-Type-Options` | `nosniff` | Prevents MIME type sniffing |
| `X-Frame-Options` | `SAMEORIGIN` | Allows framing only from same origin |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | Privacy-preserving referrer policy |
| `Content-Security-Policy` | `default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'self'; form-action 'self'` | Conservative CSP — `'unsafe-inline'` permitted to avoid breaking existing frontend |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=(), interest-cohort=()` | Disables unused APIs, opts out of FLoC |

---

## 6. Reverse Proxy Changes

### Upstream keepalive

Each upstream block now has `keepalive 32`, enabling HTTP/1.1 persistent connections between nginx and backend services.

### Upstream Connection header

`proxy_set_header Connection "";` at the `http` block level enables keepalive by clearing `Connection: close` when the upstream uses HTTP/1.1.

### Per-location Connection override

`/api/auth/` and `/` (frontend) locations now set:
- `proxy_set_header Upgrade $http_upgrade`
- `proxy_set_header Connection "upgrade"`

This provides WebSocket support for Vite HMR (development) and any future WebSocket-based features.

### Header forwarding

Every location block forwards:
- `Host $host`
- `X-Real-IP $remote_addr`
- `X-Forwarded-For $proxy_add_x_forwarded_for`
- `X-Forwarded-Proto $scheme`

### Timeouts

- `proxy_connect_timeout 30s`
- `proxy_send_timeout 60s`
- `proxy_read_timeout 60s`

### Buffering

- `proxy_buffering on` (off only for the frontend `/` location)
- `proxy_buffer_size 4k`
- `proxy_buffers 8 16k`
- `proxy_busy_buffers_size 32k`

### Gzip

Extended from basic MIME types to include `application/vnd.ms-fontobject`, `application/x-font-ttf`, `font/opentype`, `image/svg+xml`, `image/x-icon`. Added `gzip_vary on`, `gzip_proxied any`, `gzip_comp_level 5`, `gzip_min_length 256`.

---

## 7. Backward Compatibility Assessment

### Development workflow

| Scenario | Result |
|----------|--------|
| `START_AGRONEXUS.bat` | Unchanged — does not reference nginx |
| `start-nginx.ps1` (no args) | Starts HTTP on port 80 — identical behavior to pre-change |
| `start-nginx.ps1 -Stop` | Stops nginx — identical behavior |
| No SSL certificates present | nginx starts in HTTP-only mode, no errors |
| Launcher with `go run ./cmd/` | Unchanged — launcher does not start nginx |

### Production workflow

| Scenario | Result |
|----------|--------|
| `start-nginx.ps1 -UseSSL` (with valid certs) | Processes templates, starts HTTP + HTTPS + security headers |
| Docker Compose (no SSL) | HTTP on 80 only; templates remain unprocessed |
| Docker Compose (with SSL) | Mount certs, set env vars → process templates → HTTPS active on 443 |

### No backend changes

- No Go files modified
- No database changes
- No authentication changes
- No GIS changes
- No frontend changes

### No port conflicts

| Service | Port | Mode |
|---------|------|------|
| auth-service | 8001 | Both |
| customer-service | 8004 | Both |
| analytics-service | 8082 | Both |
| gis-report-service | 8083 | Both |
| frontend | 3000 | Both |
| nginx HTTP | 80 | Dev + Prod |
| nginx HTTPS | 443 | Prod only |

---

## 8. Development Configuration Example

For local development, no configuration changes are needed:

```powershell
# Start nginx in dev mode (HTTP only, port 80)
.\nginx\start-nginx.ps1
```

The `.template` files in `conf.d/` are ignored by nginx (`include conf.d/*.conf` only matches `.conf` files). Only `agronexus.conf` and `security-headers.conf` are active.

---

## 9. Production Configuration Example

### Windows (start-nginx.ps1)

```env
# .env
NGINX_HTTP_PORT=80
NGINX_HTTPS_PORT=443
NGINX_SERVER_NAME=agronexus.example.com
SSL_CERTIFICATE_PATH=nginx/ssl/cert.pem
SSL_CERTIFICATE_KEY_PATH=nginx/ssl/key.pem
```

```powershell
# Place certificates
#   nginx/ssl/cert.pem
#   nginx/ssl/key.pem

# Start nginx with SSL
.\nginx\start-nginx.ps1 -UseSSL
```

The script processes:
- `agronexus-https.conf.template` → `agronexus-https.conf`
- `agronexus-http-redirect.conf.template` → `agronexus-http-redirect.conf`

### Docker Compose

```bash
# Set environment variables
export NGINX_SERVER_NAME=agronexus.example.com
export SSL_CERTIFICATE_PATH=/etc/nginx/ssl/cert.pem
export SSL_CERTIFICATE_KEY_PATH=/etc/nginx/ssl/key.pem

# Place certificates in nginx/ssl/

# Start with Docker Compose
docker-compose up -d
```

The container startup command processes templates via `envsubst` and removes the HTTP-only config when HTTPS is active.

---

## 10. Testing Evidence

The following tests should be performed after deployment:

| Test | Method | Expected |
|------|--------|----------|
| nginx config syntax | `nginx -t` | `syntax is ok` |
| HTTP→HTTPS redirect | `curl -I http://localhost` | `301 Moved Permanently` → `Location: https://...` |
| HTTPS serves frontend | Browser to `https://localhost/` | Frontend loads, no errors |
| API proxy over HTTPS | `curl https://localhost/api/auth/login` | Auth response |
| Health endpoint | `curl https://localhost/health` | `ok` |
| Security headers | `curl -I https://localhost/` | HSTS, CSP, XFO, etc. present |
| Static assets load | Browser to `https://localhost/assets/...` | 200 OK |
| Report download | `curl https://localhost/api/reports/...` | Report response |
| Authentication | Login via HTTPS | JWT flow works |
| No mixed content | Browser console | No mixed-content warnings |
| Dev workflow | `START_AGRONEXUS.bat` | Starts all services on HTTP |

---

## 11. Known Limitations

### Self-signed certificates in development

If using self-signed certificates for development (`start-nginx.ps1 -UseSSL` without a CA), the browser will show a security warning. This is expected. For production, use certificates from a trusted CA or Let's Encrypt.

### Vite HMR and CSP

The `script-src 'unsafe-inline'` CSP directive is required for Vite's development HMR to function. In production builds, this could be tightened to `script-src 'self'` after confirming no inline scripts are used. This is a documented trade-off — the conservative default prioritizes not breaking the existing development workflow.

### HTTP redirect when HTTPS is unavailable

When running with `-UseSSL` but without valid certificates, the script falls back to HTTP-only mode. The user is warned. No redirect loop occurs because the HTTPS config is not generated.

### Template processing idempotency

`start-nginx.ps1 -UseSSL` always overwrites the processed `.conf` files. If certificates are later removed, re-running without `-UseSSL` does NOT clean up the processed files. A manual `Remove-Item nginx/conf.d/agronexus-https.conf` is needed to revert to HTTP-only.

### Docker requires mounted SSL certificates

In the Docker setup, the SSL certificate check uses `[ -f "${SSL_CERTIFICATE_PATH}" ]`. If the file is not mounted, the templates remain unprocessed and nginx runs in HTTP-only mode. Port 443 is still mapped but nginx does not listen on it.
