# AgroNexus — TryCloudflare Demo Deployment

## Audit Finding: Zero Changes Required

After full forensic inspection of every configuration, environment variable, API client,
CORS handler, Nginx directive, and hardcoded endpoint across the entire repository:

**No source-code, configuration, or infrastructure changes are required.**

The repository already supports public TryCloudflare deployment.

---

## 1. Files Modified

**None.**

All four backend Go services, the React/Vite frontend, and the Nginx reverse proxy
work without modification when accessed through a `*.trycloudflare.com` hostname.

---

## 2. Cloudflare Compatibility — Verification by Layer

### 2.1 CORS (`backend/shared/middleware/cors.go:27-30`)

```go
case "https":
    if strings.HasSuffix(u.Hostname(), ".trycloudflare.com") {
        return true
    }
```

Every service delegates to `IsOriginAllowed`:

| Service | File | CORS Mechanism |
|---------|------|----------------|
| auth-service | `backend/auth-service/cmd/main.go:92-108` | Inline middleware → `IsOriginAllowed` |
| analytics-service | `backend/analytics-service/cmd/main.go:92-108` | Inline middleware → `IsOriginAllowed` |
| gis-report-service | `backend/gis-report-service/cmd/main.go:96-112` | Inline middleware → `IsOriginAllowed` |
| customer-service | `backend/customer-service/cmd/main.go:104-121` | `gin-contrib/cors` → `AllowOriginFunc` → `IsOriginAllowed` |

The browser sends `Origin: https://<random>.trycloudflare.com`, which matches the
`*.trycloudflare.com` suffix rule under the `https` scheme. **Already works.**

### 2.2 Frontend API client base URLs

All four Axios clients use **relative paths** only:

| File | `baseURL` |
|------|-----------|
| `frontend/src/services/apiClient.ts:5` | `/api/auth` |
| `frontend/src/services/customerApi.ts:5` | `/api/customer` |
| `frontend/src/services/underwriterApi.ts:5` | `/api/underwriter` |
| `frontend/src/services/gisService.ts:6` | `/api/gis` |

No `VITE_*` environment variables are consumed anywhere in frontend source code.
The `docker-compose.yml` sets `VITE_API_BASE_URL` but it is unreferenced.

All fetch/XHR calls from the browser resolve against the current origin, which will
be the TryCloudflare URL. **Already works.**

### 2.3 Nginx `server_name`

`nginx/conf.d/agronexus.conf:28` has `server_name localhost;`.

Nginx uses the first `server` block as the default when no Server Name Indication
(SNI) match exists and only one server block listens on a port. Since this is the
**only** server block on port 80, it already accepts all hostnames including any
TryCloudflare hostname. **Already works; no change needed.**

### 2.4 Nginx Host / X-Forwarded-* / WebSocket headers

All location blocks already set:

```nginx
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

WebSocket Upgrade headers are set on `/api/auth/` and `/` — sufficient for
Cloudflare Tunnel WebSocket passthrough. **Already works.**

### 2.5 JWT authentication

JWT tokens are stored in `localStorage` (browser-side). The `Authorization: Bearer`
header is injected by Axios request interceptors. Token validation in every service
reads the JWT secret from `JWT_SECRET` env — no hostname dependency. **Already works.**

### 2.6 Report downloads

`frontend/src/services/reportApi.ts:45` uses `window.open(filePath, "_blank")`
where `filePath` is a relative URL like `/reports/plot001_soil_report.pdf`.
Nginx proxies `/reports/` to the customer service. The new tab opens against the
current origin (TryCloudflare URL). **Already works.**

### 2.7 GIS endpoints

All GIS calls go through `gisService.ts` with `baseURL: '/api/gis'`. Nginx proxies
`/api/gis/` to the GIS service at port 8083. **Already works.**

### 2.8 Static assets

Built assets are in `frontend/dist/`. The Vite dev server (port 3000) serves them.
Nginx proxies `/` to this dev server. Cloudflare Tunnel transparently forwards
all asset requests. **Already works.**

### 2.9 SPA routing (refresh)

Vite dev server handles SPA fallback natively — paths like `/customer/dashboard`
return `index.html` when accessed directly. Nginx proxies these requests to the
Vite dev server. **Already works.**

### 2.10 Content-Security-Policy

`nginx/conf.d/security-headers.conf:19` sets:

```
connect-src 'self'
```

This restricts XHR/fetch to the current origin. Since all API calls use relative
URLs (`/api/auth/...`), they resolve against the TryCloudflare origin. **Passes.**

---

## 3. Localhost / 127.0.0.1 Inventory

Every occurrence that affects deployment:

| File | Pattern | Impact |
|------|---------|--------|
| `nginx/conf.d/agronexus.conf` | `127.0.0.1:8001/8004/8082/8083/3000` | Internal upstream. Correct. |
| `nginx/conf.d/agronexus.conf` | `server_name localhost` | Only server block → no-op. |
| `.env` | Ports 8001,8004,8082,8083,3000 | Configurable. Defaults fine. |
| `frontend/vite.config.ts` | `127.0.0.1:8001/8004/8082/8083` | Dev-only proxy. Not used in production. |
| `backend/launcher/internal/process/child.go` | Ports 8001,8004,8082,8083,3000 | Launcher definition. Internal. |
| `backend/launcher/internal/readiness/checker.go` | `http://127.0.0.1:%d/health` | Health check. Internal loopback. |
| `backend/launcher/cmd/main.go` | `ports := []int{8001,8004,8082,8083,3000}` | Readiness wait. Internal. |

**All localhost/127.0.0.1 references are internal-only** — not exposed through the
Cloudflare tunnel. They govern service-to-service communication on the loopback
interface. No changes needed.

---

## 4. CORS Changes

**None required.** Already compatible.

The complete allowlist in `backend/shared/middleware/cors.go`:

| Origin | Scheme | Result |
|--------|--------|--------|
| `` (empty, non-browser) | — | Allowed |
| `http://localhost:3000` | http | Allowed (dev) |
| `http://localhost:3001` | http | Allowed (dev) |
| `http://127.0.0.1:3000` | http | Allowed (dev) |
| `http://127.0.0.1:3001` | http | Allowed (dev) |
| `https://*.trycloudflare.com` | https | **Allowed (production)** |
| All others | — | Denied |

---

## 5. Frontend Changes

**None required.**

---

## 6. Nginx Changes

**None required.**

---

## 7. Cloudflare Launch Commands

### Prerequisites

```powershell
# 1. Verify cloudflared is installed
cloudflared version

# 2. Install if missing (Windows)
#    Download from: https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/
```

### Option A — Full stack (with Nginx) [RECOMMENDED]

This preserves the exact production architecture including the reverse proxy.

```powershell
# Step 1: Start all backend services + Vite dev server
.\START_AGRONEXUS.bat

# Step 2: Start Nginx
.\nginx\start-nginx.ps1

# Step 3: Launch ephemeral TryCloudflare tunnel pointing at Nginx
cloudflared tunnel --url http://localhost:80
```

### Option B — Minimal (no Nginx)

Bypasses Nginx, proxies directly to Vite dev server.

```powershell
# Step 1: Start all backend services + Vite dev server
.\START_AGRONEXUS.bat

# Step 2: Launch ephemeral TryCloudflare tunnel pointing at Vite
cloudflared tunnel --url http://localhost:3000
```

### Option C — Fastest startup (compiled binaries)

Uses pre-compiled Go executables to skip `go run` compilation.

```powershell
# Step 1: Start each backend service in separate terminals
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location 'backend\auth-service'; .\cmd.exe"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location 'backend\customer-service'; .\cmd.exe"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location 'backend\analytics-service'; .\cmd.exe"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location 'backend\gis-report-service'; .\cmd.exe"

# Step 2: Start Vite dev server
Start-Process powershell -ArgumentList "-NoExit", "-Command", "Set-Location 'frontend'; npm run dev"

# Step 3: Start Nginx
.\nginx\start-nginx.ps1

# Step 4: Launch tunnel at Nginx
cloudflared tunnel --url http://localhost:80
```

---

## 8. Demo Verification Checklist

| # | Check | Expected Result | Verified |
|---|-------|----------------|----------|
| 1 | Open TryCloudflare URL in browser | Landing page loads | ☐ |
| 2 | Login as admin: `admin@test.com` / `admin123` | Dashboard loads | ☐ |
| 3 | Login as underwriter: `underwriter@test.com` / `admin123` | Underwriter dashboard loads | ☐ |
| 4 | Login as customer: `customer@test.com` / `admin123` | Customer dashboard loads | ☐ |
| 5 | Login as farmer: `farmer@test.com` / `farmer123` | Farmer portal works | ☐ |
| 6 | Dashboard charts render | Charts show data | ☐ |
| 7 | GIS map loads with fields | Map renders with plotted fields | ☐ |
| 8 | Policy list loads | Policies table displays | ☐ |
| 9 | Claims list loads | Claims table displays | ☐ |
| 10 | Report download opens | PDF opens in new tab | ☐ |
| 11 | Refresh browser on deep URL (`/customer/dashboard`) | Page loads without 404 | ☐ |
| 12 | Static assets (CSS, JS, images) load | No 404s in browser console | ☐ |
| 13 | JWT token refresh (wait for token expiry or check) | Automatic refresh works | ☐ |
| 14 | Logout and login again | Credentials accepted | ☐ |
| 15 | Underwriter creates a policy | Policy created successfully | ☐ |

---

## 9. URLs During Demo

```
Landing page:          https://<random>.trycloudflare.com/
Login:                 https://<random>.trycloudflare.com/login
Admin dashboard:       https://<random>.trycloudflare.com/dashboard
Customer portal:       https://<random>.trycloudflare.com/customer/dashboard
Underwriter portal:    https://<random>.trycloudflare.com/underwriter/dashboard
GIS map:               https://<random>.trycloudflare.com/dashboard/gis
Reports:               https://<random>.trycloudflare.com/customer/reports
```

The `<random>` value is printed by `cloudflared` on launch, e.g.:
```
https://apple-banana-something.trycloudflare.com
```

---

## 10. Architecture Diagram

```
                               Internet
                                  │
                  ┌───────────────┼───────────────┐
                  │               │               │
           [Browser 1]      [Browser 2]      [Browser N]
                  │               │               │
                  └───────────────┼───────────────┘
                                  │
                    (HTTPS)       │      (HTTPS)
                                  │
                     Cloudflare Edge (TLS termination)
                                  │
                    Cloudflare Tunnel (cloudflared, Warp)
                                  │
                      (HTTP, no TLS — loopback)
                                  │
                             localhost:80
                                  │
                              ┌───┴───┐
                              │ Nginx │
                              └───┬───┘
                                  │
          ┌───────────────────────┼───────────────────────┐
          │                       │                       │
    localhost:3000          localhost:8001           localhost:8004
    [Vite dev server]      [Auth Service]          [Customer Service]
    Serves SPA                                       /api/customer
    Proxies /api/* → ports                            /api/underwriter
                                                      /reports
          │
    localhost:8082           localhost:8083
    [Analytics Service]     [GIS Report Service]
    /api/analytics           /api/gis
                              /api/reports
```

---

## 11. Key Design Decisions

### Why zero changes work

| Concern | Mechanism | Why It Works |
|---------|-----------|--------------|
| API routing | Relative URLs in all Axios clients | Resolve against current origin |
| CORS | `*.trycloudflare.com` wildcard in shared middleware | Matches browser `Origin` header |
| Nginx hostname | Port 80 has only one server block → default | Accepts any `Host` header |
| WebSocket | `Upgrade`/`Connection` forwarded | Cloudflare terminates WSS → WS |
| SPA routing | Vite dev SPA fallback | Returns index.html for all paths |
| JWT | `Authorization` header | No hostname dependency |
| CSP | `connect-src 'self'` | All XHR to same origin |
| SSL | Cloudflare edge terminates TLS | Nginx receives only HTTP |

### Why TryCloudflare vs. other options

| Factor | TryCloudflare | ngrok | Self-hosted |
|--------|---------------|-------|-------------|
| Setup time | 1 command | Auth + command | DNS + cert |
| Auth | Ephemeral | Ephemeral | Config |
| Rate limit | Conservative | Conservative | None |
| Custom domain | No | Paid | Yes |
| URL stability | Changes each run | Changes each run | Fixed |

TryCloudflare is the fastest path to a public URL for a demo.
