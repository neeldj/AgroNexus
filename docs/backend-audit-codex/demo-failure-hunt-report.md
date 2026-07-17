# DEMO GATE 1 — Runtime Failure Hunt Report

## Classification Key

| Tag | Meaning |
|-----|---------|
| **CRITICAL** | App crash, white screen, permanent login loop, data corruption |
| **HIGH** | Feature completely broken, wrong data displayed, unusable page |
| **MEDIUM** | Partial feature failure, console errors, degraded UX |
| **LOW** | Cosmetic, misleading labels, stale data, edge cases |

---

## 1. CRITICAL ISSUES

### C1 — Token Refresh Race Condition (4 Axios Instances, No Mutex)

**Files:** `frontend/src/services/apiClient.ts:19-42` · `customerApi.ts:20-43` · `gisService.ts:20-44` · `underwriterApi.ts:19-43`

**Code pattern in all four:**
```ts
customerApi.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;
    const refreshToken = getRefreshToken();
    if (error.response?.status === 401 && refreshToken && !originalRequest?._retry) {
      originalRequest._retry = true;
      const response = await refreshAxios.post('/api/auth/refresh', {
        refresh_token: refreshToken,
      });
      saveTokens(response.data);
      // ...
    }
  }
);
```

**Failure scenario:** When 4 API calls hit 401 simultaneously (typical on page load), all 4 interceptors fire in parallel. Each reads the same `refreshToken` from localStorage. The first succeeds and saves new tokens. The other 3 use the **now-stale** refresh token, get 401, and call `clearTokens()` — **wiping the valid tokens that the first refresh just saved**. The user is logged out despite a successful refresh having occurred.

**Browser console:** `POST /api/auth/refresh 401 (Unauthorized)` × 3, then all subsequent API calls return `401`.

**Severity: CRITICAL — Random logout under normal API load. App becomes unusable.**

---

### C2 — No React Error Boundary (White Screen on Any Render Crash)

**File:** `frontend/src/main.tsx:42-51`

```tsx
ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <QueryClientProvider client={queryClient}>
        <App />
      </QueryClientProvider>
    </ThemeProvider>
  </React.StrictMode>,
);
```

**Failure scenario:** If any component throws during render (e.g., `user.name` where `user` is null, or a hook error), React's default error handling unmounts the entire tree and shows **nothing** — complete white screen. No error boundary wraps the app.

**Browser console:** `TypeError: Cannot read properties of null (reading 'name')` + white page.

**Severity: CRITICAL — Any render error kills the entire application.**

---

### C3 — Customer Service Zombie on Port Conflict

**File:** `backend/customer-service/cmd/main.go:77-81`

```go
go func() {
    if err := router.Run(":" + port); err != nil {
        slog.Error("server error", "error", err)
    }
}()
```

**Failure scenario:** If port 8004 is already in use, `router.Run()` returns an error. The goroutine logs it and exits. But `main()` is blocked on `<-quit` at line 85. The process stays alive **forever doing nothing** — a zombie. Health checks never respond. The launcher's readiness check hangs indefinitely.

**Contrast with the correct pattern** used by auth-service, analytics-service, and gis-service which all call `os.Exit(1)` on `router.Run()` failure.

**Severity: CRITICAL — Silent service death. No health endpoint responds. Demo hangs.**

---

### C4 — No `recover()` in ANY Goroutine — Any Panic Kills the Process

**Files:** Every `go func()` block across all 6 Go modules:

| File | Line | Goroutine |
|------|------|-----------|
| `backend/auth-service/cmd/main.go` | 33 | `server.ListenAndServe()` |
| `backend/customer-service/cmd/main.go` | 77 | `router.Run()` |
| `backend/analytics-service/cmd/main.go` | 54 | `router.Run()` |
| `backend/gis-report-service/cmd/main.go` | 56 | `router.Run()` |
| `backend/launcher/cmd/main.go` | 356, 365 | Monitor callbacks |
| `backend/launcher/internal/process/manager.go` | 63 | Per-child Monitor goroutine |
| `backend/launcher/internal/process/manager_windows.go` | 155-158 | `pipeOutput` + `cmd.Wait()` |

**Failure scenario:** A nil pointer dereference, index out of range, or closed-pipe write in **any** of these goroutines crashes the **entire process**. Gin's Recovery middleware only protects HTTP handler goroutines, not the server goroutines themselves. The `pipeOutput` goroutine in `manager.go:44-57` is particularly vulnerable — if `stdoutWriter.Write()` panics on a closed pipe, the launcher dies.

**Severity: CRITICAL — Any unexpected panic in any goroutine is fatal. No recovery anywhere.**

---

### C5 — `panic()` in Auth-Config Instead of `os.Exit(1)`

**File:** `backend/auth-service/internal/config/config.go:24`

```go
jwtSecret, err := sharedConfig.GetJWTSecret()
if err != nil {
    slog.Error("jwt secret required", "error", err)
    panic(err)  // <-- panic, not os.Exit(1)
}
```

**Failure scenario:** If `JWT_SECRET` env var is missing at startup, this dumps a raw stack trace to stderr instead of a clean log-and-exit. Inconsistent with every other service which uses `os.Exit(1)`.

**Severity: CRITICAL — Ugly crash on missing env var. Stack trace exposed in console.**

---

### C6 — Chat.js Pie Tooltip Crashes on Empty Data

**File:** `frontend/src/components/dashboard/Dashboard.tsx:201-212,275`

```ts
const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0);
```

**Failure scenario:** If `data.policyByStatus` is `{}` (empty object — e.g., fresh DB), `Object.values(data.policyByStatus)` returns `[]. The dataset's`data`is`[]. When the user hovers over the empty pie chart, the tooltip callback calls`.reduce()` on an empty array: `TypeError: reduce of empty array with no initial value`. This crashes the tooltip renderer.

**Browser console:** `Uncaught TypeError: Reduce of empty array with no initial value` on chart hover.

**Severity: CRITICAL — Chart interaction crashes. Replaces the dashboard with a console error.**

---

### C7 — No Role Authorization on Any Backend Route

**Files:** All route setup files across all 4 services.

**Observation:** The JWT middleware correctly validates tokens and extracts `user_id`, `email`, `role`. But **no route checks the `role` claim**. A farmer can call underwriter endpoints and vice versa.

**Failure scenario:** A customer who inspects the network tab can directly call `POST /api/underwriter/policies` or `PUT /api/underwriter/claims/:id/status` with their valid JWT. The backend processes the request without checking if the user has the "underwriter" or "admin" role.

**Severity: CRITICAL — Privilege escalation via any valid JWT. Any authenticated user can impersonate any role.**

---

## 2. HIGH ISSUES

### H1 — Null `field.coordinates` Crashes Polygon Renderer

**File:** `frontend/src/components/dashboard/GISDashboard.tsx:73`

```ts
const coordinates: L.LatLngTuple[] = field.coordinates.map(([lat, lon]) => [lat, lon]);
```

**Failure scenario:** If any field has `coordinates: null` in the DB, `.map()` on null throws: `TypeError: Cannot read properties of null (reading 'map')`. The entire PolygonRenderer crashes. The map renders without any polygons and the error is caught only by the generic `catch` block at line 101. The `coordinates.length < 3` guard at line 76 is **never reached**.

**Browser console:** `❌ Error adding polygon for FarmerName: TypeError: Cannot read properties of null (reading 'map')`

**Severity: HIGH — Single bad coordinate entry wipes the entire map layer silently.**

---

### H2 — CustomerDashboard Loads 5 APIs Without Error Handling — Spinner Never Resolves

**File:** `frontend/src/pages/customer/CustomerDashboard.tsx:48-74`

```ts
async function load() {
    setPolicies(await getPolicies());
    setClaims(await getClaims());
    setReports(await getReports());
    setNotifications(await getNotifications());
    setNotificationCount(await getUnreadCount());
}
load();  // NOT caught
```

**Failure scenario:** If any of the 5 API calls throws (network error, 500, 401), the entire `load()` promise rejects. **None** of the remaining `setXxx` calls execute. The rejection is unhandled — no `.catch()`, no `try/catch`. The page renders with all counts at `0` and empty lists. No error state is shown.

**Browser console:** `Uncaught (in promise) AxiosError: Network Error`

**Severity: HIGH — The entry point of the customer portal silently fails when any single API is down.**

---

### H3 — `localStorage` Calls Without try/catch — Crashes in Private Browsing

**Files:** `frontend/src/utils/tokenManager.ts:7,8,12,16,20,21` · `frontend/src/components/customer/CustomerHeader.tsx:126`

```ts
localStorage.setItem(ACCESS_TOKEN_KEY, tokens.access_token);
localStorage.getItem(ACCESS_TOKEN_KEY);
localStorage.removeItem(ACCESS_TOKEN_KEY);
```

**Failure scenario:** Firefox/Safari private browsing throws `DOMException: Failed to read the 'localStorage' property from 'Window'` when storage is disabled. Every `setItem`, `getItem`, and `removeItem` call propagates an uncaught exception. The app becomes completely unusable on login.

**Browser console:** `DOMException: Access is denied for this document.`

**Severity: HIGH — App unusable in private browsing mode. Works on Chrome private (looser rules) but fails on Firefox/Safari.**

---

### H4 — Report PDF Generation Requires Node.js + Chromium — Silent Breakage

**File:** `backend/gis-report-service/internal/services/report_service.go:62-66`

```go
cmd := exec.Command("node", filepath.Join(s.scriptDir, "capture-dashboard.cjs"), token)
output, err := cmd.CombinedOutput()
```

**Failure scenario:** The report generation calls `exec.Command("node", ...)` which fails with `fork/exec node: no such file or directory` if Node.js is not installed or not on PATH. Even with Node.js, the script `capture-dashboard.cjs` requires `playwright` and Chromium. Either missing produces `exit status 1`. The frontend shows `alert("Failed to generate report.")`.

**Additionally:** The screenshot scripts navigate to `http://localhost:3000`. When running behind Nginx (port 80), the scripts cannot reach the frontend on port 3000 if the working directory or network namespace differs.

**Backend error log:** `ERROR: dashboard screenshot failed: exit status 1`

**Severity: HIGH — Report generation is completely non-functional in most deployment contexts.**

---

### H5 — Report Screenshot Capture Navigates to Wrong URL or Timeout

**File:** `frontend/scripts/capture-dashboard.cjs:34-46` · `capture-map.cjs:59-77`

```javascript
await page.goto(BASE_URL, { waitUntil: "networkidle" });
await page.goto(`${BASE_URL}/dashboard/gis`, { waitUntil: "networkidle" });
```

**Failure scenario:** `BASE_URL` defaults to `http://localhost:3000` (hardcoded in the scripts). When the backend runs via Nginx on port 80, the script cannot reach port 3000. The `page.goto` times out after 30 seconds. Even if reachable, `page.waitForSelector(".leaflet-container")` fails if the Leaflet map did not load (missing popup marker icons, CDN blocking).

**Also:** The JWT is injected via `addInitScript` — but the script runs `page.goto(BASE_URL)` immediately. If the frontend checks token on mount before the init script fires, the page redirects to login, and the screenshot captures a blank login page.

**Severity: HIGH — Every PDF generated contains a blank/incorrect image.**

---

### H6 — Dynamic CORS Without `Vary: Origin` Header

**Files:** `backend/analytics-service/cmd/main.go:96-98` · `backend/auth-service/cmd/main.go` · `backend/gis-report-service/cmd/main.go`

```go
if middleware.IsOriginAllowed(origin) {
    c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
    c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
}
// Missing: c.Writer.Header().Set("Vary", "Origin")
```

**Failure scenario:** The `Access-Control-Allow-Origin` is dynamically set per request. Per CORS spec, any dynamic value requires `Vary: Origin` to prevent cache serving wrong CORS headers. Without it, a CDN or browser cache could serve the response to the wrong origin, causing CORS failures.

**Severity: HIGH — Intermittent CORS failures under load or behind caching proxies.**

---

### H7 — Missing `rows.Err()` After Row Iteration (20+ Functions)

**Files:** 20+ functions across `customer-service`, `analytics-service`, and `gis-report-service`:

| File | Function |
|------|----------|
| `customer-service/internal/services/claim_service.go` | `GetClaimsByPolicy`, `GetClaimsByFarmer`, `GetClaimDocuments`, `GetAllClaims` |
| `customer-service/internal/services/claim_document_service.go` | `GetDocuments` |
| `customer-service/internal/services/policy_service.go` | `GetPoliciesByFarmer`, `GetAllPolicies`, `GetAllFarmers`, `GetPlotsByFarmer` |
| `customer-service/internal/services/notification_service.go` | `GetNotifications` |
| `customer-service/internal/services/farmer_service.go` | `GetLandPlots` |
| `customer-service/internal/services/report_service.go` | `GetReportsByFarmer` |
| `analytics-service/internal/services/analytics_service.go` | `GetRecentPolicies`, `GetFilterOptions` (×6) |
| `gis-report-service/internal/services/gis_service.go` | `GetFieldsByFarmer`, `GetFieldsByDistrict` |

**Code pattern:**
```go
for rows.Next() {
    // scan fields
}
// rows.Err() NOT checked
return results, nil
```

**Failure scenario:** If a DB connection error or disk I/O error occurs mid-iteration, `rows.Next()` returns `false` due to the error. The function returns a **partial result set** with `nil` error. Downstream code treats the incomplete data as complete.

**Severity: HIGH — Silent data loss. Partial results served as complete. All dashboard numbers could be wrong.**

---

### H8 — `/reports` Static File Server Without Any Authentication

**File:** `backend/customer-service/cmd/main.go:102`

```go
router.Static("/reports", "./reports")
```

**Failure scenario:** The `/reports` directory is served as static files with zero authentication. Anyone who can reach the service can download any generated report file — including sensitive farmer data, GIS maps, and financial information. The JWT middleware is only applied to `/api/customer/*` and `/api/underwriter/*` groups, not to `/reports`.

**Severity: HIGH — Sensitive reports exposed without authentication.**

---

### H9 — Stored Report Download Path Mismatch (Wrong Service Serves Files)

**Files:** `nginx/conf.d/agronexus.conf:100-117` · `backend/customer-service/cmd/main.go:102` · `frontend/src/services/reportApi.ts:42-46`

The `/reports/` location in Nginx proxies to the **customer service** (port 8004). Customer service serves via `router.Static("/reports", "./reports")` from its **own** `./reports` directory. But generated reports live in the **gis-service's** `reports/` directory. The API in the gis-service generates a PDF and sends it directly via `c.FileAttachment` — it does NOT save it to the customer-service's `reports/`.

**Failure scenario:** If the API returns a stored report path like `"/reports/dashboard_report.pdf"`, the browser navigates there. Nginx sends the request to the customer service. Customer service looks for the file in its own `./reports/` directory. The file doesn't exist there → 404.

**Browser console:** `GET /reports/dashboard_report.pdf 404 (Not Found)`

**Severity: HIGH — Stored report links permanently broken.**

---

### H10 — Report Upload Directory Not Accessible via HTTP

**Files:** `backend/customer-service/internal/handlers/claim_document_handler.go:42-52` · `nginx/conf.d/agronexus.conf`

Claims documents are uploaded to `uploads/claims/` on the customer-service filesystem. But Nginx has **no location block** for `/uploads/`. After a document is uploaded, its stored path (`uploads/claims/doc.pdf`) cannot be retrieved via HTTP.

**Browser console:** `GET /uploads/claims/doc.pdf 404 (Not Found)`

**Severity: HIGH — Uploads succeed but are permanently inaccessible — data loss scenario.**

---

## 3. MEDIUM ISSUES

### M1 — Leaflet Marker Icons Missing (CSS/Icon Bundle Path)

**File:** `frontend/src/components/dashboard/GISDashboard.tsx:238-248`

The project imports `leaflet` and `react-leaflet` but does **not** import `leaflet/dist/leaflet.css`. The CSS must be explicitly imported in Vite builds. Additionally, Leaflet's default marker icon path (`/images/marker-icon.png`) does not exist in bundled deployments — the standard fix (`delete L.Icon.Default.prototype._getIconUrl`) is absent.

**Browser console:** `GET /images/marker-icon.png 404 (Not Found)` × 2

**Severity: MEDIUM — Map renders but controls have broken icons.**

### M2 — Unhandled Promise in CustomerLayout — Header Name Never Loads

**File:** `frontend/src/components/customer/CustomerLayout.tsx:95-113`

```ts
async function loadHeader() {
    const farmer = await getFarmer();
    setFarmerName(farmer.name);
    const unread = await getUnreadNotificationCount();
    setUnreadCount(unread.count);
}
loadHeader();  // NOT caught
```

**Failure scenario:** If `getFarmer()` throws (unauthenticated, network error), the promise rejects unhandled. `setFarmerName` is never called — the header shows "Farmer" placeholder instead of the actual name. `getFarmer()` itself throws `new Error("User not authenticated")` if `user` is null (`farmerApi.ts:32`).

**Browser console:** `Uncaught (in promise) Error: User not authenticated`

**Severity: MEDIUM — Header partially broken. User name not displayed.**

### M3 — Unhandled Promise in ClaimsPage — Withdraw Fails Silently

**File:** `frontend/src/pages/customer/ClaimsPage.tsx:122-145`

```ts
async function loadClaims() {
    const data = await getClaims();  // NO try/catch
    setClaims(data);
}
useEffect(() => { loadClaims(); }, []);  // NOT caught

async function handleWithdraw(id: string) {
    await withdrawClaim(id);  // NO try/catch
    loadClaims();             // also unhandled
}
```

**Failure scenario:** `getClaims()` throws → unhandled rejection. `handleWithdraw` also has no try/catch. If withdrawal API call fails, the user sees no error feedback — the button appears to do nothing.

**Browser console:** `Uncaught (in promise) AxiosError: Network Error`

**Severity: MEDIUM — Claims list and withdrawal silently broken.**

### M4 — Unhandled Promise in Notifications — Mark-as-Read Fails Silently

**File:** `frontend/src/pages/customer/NotificationPage.tsx:25-50`

```ts
const handleRead = async (id: string) => {
    await markNotificationRead(id);  // NO try/catch
    loadNotifications();             // cascading failure
};
```

**Failure scenario:** If `markNotificationRead` throws, the rejection is unhandled. The user taps "Mark as Read" — nothing happens. No error feedback.

**Browser console:** `Uncaught (in promise) AxiosError`

**Severity: MEDIUM — Notification actions silently fail.**

### M5 — Unhandled Promise in CreateClaimPage — Dropdown Never Populates

**File:** `frontend/src/pages/customer/CreateClaimPage.tsx:28-39`

```ts
useEffect(() => {
    async function loadPolicies() {
        const data = await getPolicies();  // NO try/catch
        setPolicies(data);
    }
    loadPolicies();  // NOT caught
}, []);
```

**Failure scenario:** `getPolicies()` throws → unhandled rejection. Policy dropdown remains empty (initial `[]`). User cannot select a policy to create a claim.

**Browser console:** `Uncaught (in promise) Error: User not authenticated`

**Severity: MEDIUM — Claim creation page rendered with empty dropdown.**

### M6 — Unhandled Promise in ProfilePage — False "Success" Alert

**File:** `frontend/src/pages/customer/ProfilePage.tsx:50-58`

```ts
const handleSubmit = async () => {
    await requestProfileUpdate(farmer);  // NO try/catch
    alert("Profile update request submitted");  // fires on failure too!
};
```

**Failure scenario:** If `requestProfileUpdate` throws, the `alert()` still fires (after the rejection microtask but before the error propagates). User sees a misleading "success" message after a failed update.

**Browser console:** `Uncaught (in promise) AxiosError: Request failed with status code 500`

**Severity: MEDIUM — Profile update silently fails with false success alert.**

### M7 — `Promise.all` in UnderwriterDashboard Drops Partial Results

**File:** `frontend/src/pages/underwriter/UnderwriterDashboard.tsx:129`

```ts
const [p, c] = await Promise.all([getAllPolicies(), getAllClaims()]);
```

**Failure scenario:** If `getAllPolicies()` fails, `Promise.all` rejects immediately. `getAllClaims()` result is lost even if it succeeded. Could use `Promise.allSettled` to preserve partial data.

**Severity: MEDIUM — Both dashboard sections fail together when only one API errors.**

### M8 — `window.open` in Async Function — Popup Blocker Silent Failure

**File:** `frontend/src/services/reportApi.ts:45`

```ts
export const downloadReport = async (filePath: string) => {
    window.open(filePath, "_blank");
};
```

**Failure scenario:** Modern browsers block `window.open()` if not triggered by a direct user gesture. Since `downloadReport` is `async`, by the time the function body executes, the browser no longer considers it a user gesture. The popup is silently blocked with no feedback.

**Browser console:** `Popup blocked` (Chrome/Brave) or silent failure.

**Severity: MEDIUM — Report download button appears to do nothing.**

### M9 — `NULL SUM(premium_amount)` Not Checked — Silent Zero Value

**File:** `backend/analytics-service/internal/services/analytics_service.go:62`

```go
var totalPremium sql.NullFloat64
err = s.db.QueryRow("SELECT SUM(premium_amount) FROM policies").Scan(&totalPremium)
overview.TotalPremium = totalPremium.Float64  // No check of totalPremium.Valid
```

**Failure scenario:** If the `policies` table is empty (fresh DB, no seed data), `SUM(premium_amount)` returns `NULL`. `.Float64` defaults to `0.0`. The dashboard reports `"total_premium": 0` instead of an indication that no data exists.

**Severity: MEDIUM — Silent zero value instead of "no data" indicator.**

### M10 — `user?.id` Stringified as "undefined" in Notification API Call

**File:** `frontend/src/services/notificationApi.ts:47-51`

```ts
const { user } = getAuthState();
const res = await customerApi.get(`/notifications?farmerId=${user?.id}`);
```

**Failure scenario:** If `getAuthState()` returns `{ user: null }`, `user?.id` is `undefined`. Template literal produces the string `"undefined"`. API call: `GET /api/customer/notifications?farmerId=undefined`. Backend queries `WHERE farmer_id = 'undefined'`, returns no results. Silent data loss.

**Severity: MEDIUM — "No notifications" shown even when notifications exist.**

### M11 — PDF Image Inclusion Without Error Handling

**File:** `backend/gis-report-service/internal/services/report_service.go:110-120,222-232`

```go
pdf.Image(
    filepath.Join(s.screenshotDir, "dashboard.png"),
    10, pdf.GetY(), 190, 0, false, "", 0, "",
)
```

**Failure scenario:** `gofpdf.Fpdf.Image()` does not return an error. If the screenshot file was not generated (Node.js failed, Playwright not installed, screenshot directory missing), the library may panic internally or produce a corrupt PDF.

**Severity: MEDIUM — Corrupt/blank PDF served without error feedback.**

### M12 — Temp PDF File May Be Deleted Before Response Finished

**File:** `backend/gis-report-service/internal/handlers/report_handler.go:49,67`

```go
outputPath := h.reportService.TempFilename("filtered_report", "pdf")
defer os.Remove(outputPath)
// ...
c.FileAttachment(outputPath, "filtered_report.pdf")
```

**Failure scenario:** `defer os.Remove(outputPath)` runs after `c.FileAttachment()` returns. But Go's HTTP server flushes asynchronously. The file may be deleted before the OS finishes reading it for the response. Nginx's `sendfile on` reads directly from disk — if deletion happens before DMA completes, the client receives a truncated/corrupt PDF.

**Severity: MEDIUM — Intermittent corrupt PDF downloads under load.**

---

## 4. LOW ISSUES

### L1 — `formatDate` Produces "Invalid Date" for Null/Undefined Input

**File:** `frontend/src/utils/date.ts:3`

```ts
export function formatDate(date: string) {
    return new Date(date).toLocaleDateString("en-IN", { ... });
}
```

**Failure scenario:** If `date` is `undefined`, `new Date(undefined)` returns "Invalid Date", then `toLocaleDateString()` returns "Invalid Date". If `date` is `null`, `new Date(null)` returns epoch (Jan 1 1970), which is misleading.

**Severity: LOW — Shows "Invalid Date" or "1 January 1970" instead of intended date.**

### L2 — `useParams` Non-Null Assertion `id!` Passes `undefined` to API

**Files:** `frontend/src/pages/customer/PolicyDetailsPage.tsx:83,101` · `ClaimDetailsPage.tsx:42,61,64` · `EditPolicyPage.tsx:102`

```ts
const { id } = useParams();
await createPolicyChangeRequest(id!, data);
```

**Failure scenario:** If the route renders without `:id` param, `id` is `undefined`. The `!` assertion suppresses TypeScript's warning but not the runtime behavior. API call: `POST /api/customer/policies/undefined/change-request` → 404.

**Severity: LOW — Edge case; only occurs on malformed navigation.**

### L3 — Unknown `role` Param in Login Page Produces Wrong Portal Title

**File:** `frontend/src/components/auth/LoginPage.tsx:26-31,112`

```tsx
const { role } = useParams();
const defaultEmail = role === 'customer' ? 'customer@test.com' : 
                     role === 'underwriter' ? 'underwriter@test.com' : 
                     'admin@test.com';
```

**Failure scenario:** Navigating to `/login/unknownRole` falls through to `admin@test.com` test credentials. Page title shows "AgroNexus Unknownrole Portal" (lowercase "r" due to `charAt(0).toUpperCase()` only on first letter).

**Severity: LOW — Cosmetic. Wrong portal title for invalid role URL.**

### L4 — `EditPolicyPage` Null Data Produces "undefined" String in Form

**File:** `frontend/src/pages/underwriter/EditPolicyPage.tsx:85-86`

```ts
premium_amount: String(p.premium_amount || ""),
```

**Failure scenario:** If `p` is `null` (API returns 200 with null body), `p.premium_amount` throws `TypeError` at the `|| ""` check because property access on null throws before the coalescing evaluates.

**Severity: LOW — Edge case if policy not found but API returns 200 with null.**

### L5 — `DashboardCharts.tsx` Uses Hardcoded Static Data

**File:** `frontend/src/components/dashboard/DashboardCharts.tsx:25-48`

All chart data (`ALL_DATA`, `FILTERED_DATA`, `BAR_DATA`) is hardcoded — not fetched from API. The charts show fictional policy counts (e.g., 594,000 policies) regardless of actual database contents. This is misleading during a demo.

**Severity: LOW — Charts show fictional data. Misleading during demo.**

---

## 5. RUNTIME CRASH RISKS

| # | Scenario | Trigger | File |
|---|----------|---------|------|
| R1 | Auth service `panic()` if JWT_SECRET missing | `JWT_SECRET` env var not set | `backend/auth-service/internal/config/config.go:24` |
| R2 | Customer service zombie on port conflict | Port 8004 already in use | `backend/customer-service/cmd/main.go:77-81` |
| R3 | Goaheadure `panic()` in pipeOutput | Closed stdout pipe | `backend/launcher/internal/process/manager.go:44-57` |
| R4 | Any goroutine panic kills process | Nil pointer, closed channel, index OOB | Every `go func()` block across codebase |
| R5 | `gofpdf.Image()` panic on missing screenshot | Playwright/Node.js not installed | `backend/gis-report-service/internal/services/report_service.go:110` |
| R6 | Leaflet crash on null coordinates | DB field with `coordinates IS NULL` | `frontend/src/components/dashboard/GISDashboard.tsx:73` |
| R7 | Chart.js `reduce` on empty array | Empty `policies` table | `frontend/src/components/dashboard/Dashboard.tsx:275` |
| R8 | `localStorage` DOMException in private browsing | Safari/Firefox private mode | `frontend/src/utils/tokenManager.ts:7-21` |
| R9 | React white screen on render error | Any unhandled render exception | `frontend/src/main.tsx:42-51` |
| R10 | Token refresh race → cascading 401 storm | Multiple concurrent 401 responses | 4 Axios interceptor files |

---

## 6. BROWSER CONSOLE RISKS

| Console Message | Source | When |
|-----------------|--------|------|
| `Uncaught (in promise) AxiosError: Network Error` | CustomerDashboard, ClaimsPage, NotificationsPage, CreateClaimPage, ProfilePage | Network failure on any page load |
| `Uncaught (in promise) Error: User not authenticated` | CustomerLayout, CustomerDashboard, ClaimsPage | Token expired/missing before API call |
| `POST /api/auth/refresh 401 (Unauthorized)` × N | apiClient.ts, customerApi.ts, gisService.ts, underwriterApi.ts | Token refresh race (N = number of concurrent 401s) |
| `GET /images/marker-icon.png 404 (Not Found)` | GISDashboard.tsx (Leaflet) | Missing Leaflet asset bundling |
| `TypeError: reduce of empty array with no initial value` | Dashboard.tsx:275 | Chart hover on empty pie data |
| `TypeError: Cannot read properties of null (reading 'map')` | GISDashboard.tsx:73 | Null field.coordinates |
| `DOMException: Access is denied for this document.` | tokenManager.ts | Private browsing mode |
| `GET /reports/*.pdf 404 (Not Found)` | reportApi.ts | Stored report path mismatch |
| `GET /uploads/claims/* 404 (Not Found)` | claim_document_handler.go | No Nginx location for uploads |
| `Failed to load PDF document.` | browser built-in | Corrupt temp file deletion race |
| `Popup blocked` | reportApi.ts:45 | Async window.open popup blocker |
| `Error: Cannot find module 'playwright'` | gis backend logs | Node/Playwright not installed |

---

## 7. NETWORK REQUEST RISKS

| Request | Expected Status | Failure Mode |
|---------|----------------|--------------|
| `POST /api/auth/login` | 200 | Missing DB table → 500; Wrong Origin → CORS 403 |
| `POST /api/auth/verify-otp` | 200 | Missing otps table → 500 |
| `POST /api/auth/refresh` | 200 | Stale refresh token → 401 → clearTokens → logout |
| `GET /api/auth/validate` | 200 | Expired token → 401 → cascade |
| `GET /api/customer/dashboard` | 200 | No DB table → 500; JWT expired → 401 |
| `GET /api/customer/policies` | 200 | No policies table → 500 |
| `GET /api/customer/claims` | 200 | No claims table → 500 |
| `GET /api/customer/notifications?farmerId=undefined` | 200 (empty) | `user?.id` is undefined → string "undefined" |
| `GET /api/customer/reports` | 200 | No reports table → 500 |
| `GET /api/analytics/dashboard` | 200 | Missing SUM() → returns NULL as 0; JWT needed |
| `GET /api/gis/fields` | 200 | No land_plots table → 500; null coordinates break render |
| `POST /api/reports/filter` | 200 | Node.js missing → 500; Playwright missing → 500 |
| `GET /reports/*.pdf` | 200 | Wrong service serves → 404 |
| `GET /uploads/claims/*` | 200 | No Nginx location → 404 |
| `OPTIONS /api/*` | 204 | Origin not in allowlist → missing ACAO header → CORS blocked |
| WebSocket (Vite HMR) | — | Cloudflare Tunnel supports WS → OK |

---

## 8. EXACT FILES CAUSING EACH ISSUE

| Issue | Primary File(s) |
|-------|-----------------|
| C1 — Token refresh race | `frontend/src/services/apiClient.ts:19-42`, `customerApi.ts:20-43`, `gisService.ts:20-44`, `underwriterApi.ts:19-43` |
| C2 — No Error Boundary | `frontend/src/main.tsx:42-51` |
| C3 — Zombie customer service | `backend/customer-service/cmd/main.go:77-81` |
| C4 — No goroutine recover | Every `go func()` in `backend/*/cmd/main.go`, `manager.go`, `manager_windows.go`, `manager_unix.go` |
| C5 — panic() in config | `backend/auth-service/internal/config/config.go:24` |
| C6 — Chart.js empty reduce | `frontend/src/components/dashboard/Dashboard.tsx:275` |
| C7 — No role auth | All `router.Group` definitions in `backend/*/cmd/main.go` |
| H1 — Null coords crash | `frontend/src/components/dashboard/GISDashboard.tsx:73` |
| H2 — CustomerDashboard unhandled | `frontend/src/pages/customer/CustomerDashboard.tsx:48-74` |
| H3 — localStorage no try/catch | `frontend/src/utils/tokenManager.ts:7,8,12,16,20,21` |
| H4 — Node.js dependency | `backend/gis-report-service/internal/services/report_service.go:62-66` |
| H5 — Screenshot navigation | `frontend/scripts/capture-dashboard.cjs:34-46` |
| H6 — CORS no Vary header | `backend/analytics-service/cmd/main.go:96-98` |
| H7 — Missing rows.Err() | 20+ functions in 3 services (see list above) |
| H8 — Reports without auth | `backend/customer-service/cmd/main.go:102` |
| H9 — Stored report 404 | `nginx/conf.d/agronexus.conf:100-117`, `reportApi.ts:42-46` |
| H10 — Uploads not served | `nginx/conf.d/agronexus.conf` (no `/uploads/` location) |
| M1 — Leaflet marker icons | `frontend/src/components/dashboard/GISDashboard.tsx` |
| M2 — Header unhandled | `frontend/src/components/customer/CustomerLayout.tsx:95-113` |
| M3 — ClaimsPage unhandled | `frontend/src/pages/customer/ClaimsPage.tsx:122-145` |
| M4 — Notifications unhandled | `frontend/src/pages/customer/NotificationPage.tsx:25-50` |
| M5 — CreateClaim unhandled | `frontend/src/pages/customer/CreateClaimPage.tsx:28-39` |
| M6 — Profile false success | `frontend/src/pages/customer/ProfilePage.tsx:50-58` |
| M7 — Promise.all partial loss | `frontend/src/pages/underwriter/UnderwriterDashboard.tsx:129` |
| M8 — Popup blocker async | `frontend/src/services/reportApi.ts:45` |
| M9 — NULL SUM unchecked | `backend/analytics-service/internal/services/analytics_service.go:62` |
| M10 — "undefined" in URL | `frontend/src/services/notificationApi.ts:50,68,78` |
| M11 — pdf.Image no error | `backend/gis-report-service/internal/services/report_service.go:110,222` |
| M12 — Temp file deletion race | `backend/gis-report-service/internal/handlers/report_handler.go:49,67` |
| L1 — Invalid Date | `frontend/src/utils/date.ts:3` |
| L2 — id! non-null assertion | `PolicyDetailsPage.tsx:83,101`, `ClaimDetailsPage.tsx:42,61,64`, `EditPolicyPage.tsx:102` |
| L3 — Unknown role title | `frontend/src/components/auth/LoginPage.tsx:26-31,112` |
| L4 — Null form data | `frontend/src/pages/underwriter/EditPolicyPage.tsx:77-86` |
| L5 — Hardcoded chart data | `frontend/src/components/dashboard/DashboardCharts.tsx:25-48` |

---

## DEMO SURVIVAL GUIDE: Top 5 Must-Avoid Failure Paths

### Path 1: Fresh DB without seed data
```
Start → Login (works, seed users exist)
     → Dashboard → analytics queries policies table → empty → SUM=NULL → 0 shown
     → Dashboard → GIS fields empty → chart renders empty → hover crashes
     → Reports → generate PDF → 500 (Node.js missing) → alert()
```
**Kill:** Charts + Reports. **Mitigation:** Verify seed data ran before demo.

### Path 2: Token refresh storm on page load
```
Login → dashboard loads 4+ APIs simultaneously
     → All APIs return 401 (token about to expire)
     → 4 interceptor instances race to refresh
     → 3 use stale refresh token → clearTokens()
     → User redirected to login mid-demo
```
**Kill:** Login loop. **Mitigation:** Log in fresh within 15 min of demo start.

### Path 3: Network blip during dashboard load
```
Customer dashboard loads → 5 sequential awaits
     → getPolicies() throws Network Error
     → load() rejects unhandled
     → Page renders with all 0s, empty lists
     → Demo presenter sees blank dashboard
```
**Kill:** Customer portal. **Mitigation:** Reload page.

### Path 4: Report download attempt
```
Click "Generate PDF" → POST /api/reports/filter
     → gis-service runs exec.Command("node", ...)
     → "node: no such file or directory"
     → 500 response → alert("Failed to generate report")
```
**Kill:** Reports. **Mitigation:** Verify Node.js + Playwright installed.

### Path 5: GIS map with null coordinate field
```
Navigate to /dashboard/gis
     → gisService.getFields() returns data
     → One field has coordinates: null
     → .map() throws TypeError
     → Map renders with no polygons, error in console
```
**Kill:** GIS map. **Mitigation:** Verify all fields in DB have valid coordinates.
