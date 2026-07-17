# Bootstrap Frontend Readiness Contract Correction Report — BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_001

**CORRECTION_ID:** BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_001
**CORRECTION_DATE:** 2026-07-13
**PLATFORM:** Windows (win32)
**VALIDATOR:** Codex Engineering Agent
**CORRECTION_TYPE:** Launcher production source + test + correction report
**AUTHORIZED_BY:** BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_001 correction gate

---

## 1. Correction Metadata

| Field | Value |
|-------|-------|
| CORRECTION_ID | BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_001 |
| CORRECTION_DATE | 2026-07-13 |
| PLATFORM | Windows (win32) |
| VALIDATOR | Codex Engineering Agent |
| CORRECTION_TYPE | Launcher production source + test + correction report |
| PRECONDITION_PASSES | BOOTSTRAP_CHANGE_DESIGN.md, BOOTSTRAP_COMPLETE_ISOLATED_RUNTIME_VALIDATION_001.md, BOOTSTRAP_COMPLETE_RUNTIME_VALIDATION_EVIDENCE_AND_SAFETY_RECONCILIATION_001.md, BOOTSTRAP_FULL_REVALIDATION_RESULT_CLASSIFICATION_CORRECTION_001.md |
| CANONICAL_SOURCE_OF_TRUTH | `docs/backend-modernization/plans/BOOTSTRAP_CHANGE_DESIGN.md` |

## 2. Accepted Forensic Determination

**FRONTEND_READINESS_CONTRACT_CLASSIFICATION:** LAUNCHER_FRONTEND_CONTRACT_DEFECT

As established in BOOTSTRAP_COMPLETE_RUNTIME_VALIDATION_EVIDENCE_AND_SAFETY_RECONCILIATION_001.md Section 6 (F001-F012):

The launcher's frontend readiness probe (`backend/launcher/internal/readiness/checker.go:46`, hardcoded `http://127.0.0.1:%d/`) and frontend launch command (`backend/launcher/internal/process/child.go:44`, `npm run dev` without `--host`) are internally inconsistent. The launcher requires IPv4 loopback readiness without guaranteeing that the child it launches binds to IPv4 loopback.

## 3. Pre-Correction Launch Contract

Source file: `backend/launcher/internal/process/child.go:41-46`

```go
{
    Label:   "frontend",
    Port:    3000,
    Cmd:     "npm",
    Args:    []string{"run", "dev"},
    WorkDir: "frontend/",
}
```

Effective command: `npm run dev`
Effective working directory: `frontend/`
No `--host` argument passed to the Vite dev server.
Vite default host binding is system-dependent (may bind IPv6 or IPv4).

## 4. Pre-Correction Readiness Contract

Source file: `backend/launcher/internal/readiness/checker.go:44-60`

```go
func (c *Checker) WaitForGeneric(label string, port int) error {
    deadline := time.Now().Add(c.Timeout)
    url := fmt.Sprintf("http://127.0.0.1:%d/", port)
    ...
}
```

For frontend (port=3000): HTTP GET `http://127.0.0.1:3000/`
Hardcoded IPv4 loopback address 127.0.0.1.

## 5. Exact Inconsistency

| Aspect | Launch Contract | Readiness Contract |
|--------|----------------|-------------------|
| Host binding | Not specified (Vite default) | 127.0.0.1 (hardcoded) |
| Port | 3000 | 3000 |
| Path | N/A (process launch) | / |

The launcher requires the frontend to be reachable at `127.0.0.1:3000` but does not instruct the frontend to bind to `127.0.0.1`.

## 6. Exact Source Correction

### File: `backend/launcher/internal/process/child.go:44`

**FROM:**
```go
Args: []string{"run", "dev"},
```

**TO:**
```go
Args: []string{"run", "dev", "--", "--host", "127.0.0.1"},
```

Effective corrected command: `npm run dev -- --host 127.0.0.1`

### File: `backend/launcher/internal/readiness/checker.go` (minimal testability extraction)

Added exported constants to allow production readiness URL format to be tested:

```go
const (
    HealthEndpointFormat = "http://127.0.0.1:%d/health"
    GenericEndpointFormat = "http://127.0.0.1:%d/"
)
```

The functions now use these constants instead of inline format strings:
- `WaitForHealthEndpoint` uses `fmt.Sprintf(HealthEndpointFormat, port)`
- `WaitForGeneric` uses `fmt.Sprintf(GenericEndpointFormat, port)`

This is the smallest launcher-internal extraction necessary to make the production readiness contract testable. No behavioral change.

### File: `backend/launcher/cmd/readiness_contract_test.go`

Complete rewrite adding FRC001-FRC010 regression tests that inspect the actual production `process.BackendChildren` variable and the exported `readiness.*EndpointFormat` constants.

## 7. Why Explicit `127.0.0.1` Binding is Selected

1. The launcher readiness probe already hardcodes `127.0.0.1` (checker.go:46).
2. The canonical design does not prohibit explicit IPv4 loopback binding for the frontend child.
3. `--host 127.0.0.1` is the standard Vite CLI flag to bind to a specific address.
4. The `--` npm passthrough is standard npm semantics for forwarding args to the script.
5. The proxy routing in `vite.config.ts` and `vite.config.js` uses `http://127.0.0.1:<service_port>` for proxy targets, which is independent of the Vite dev server's own listen address.

## 8. Why Vite Config Was Not Modified

1. The non-modification rule explicitly prohibits modifying frontend source, Vite configuration, or package.json.
2. The inconsistency is a launcher-internal contract defect — the launcher should pass the correct arguments to its child process.
3. Modifying `vite.config.ts` to add `server.host: '127.0.0.1'` would be an alternative approach but would modify frontend configuration, which is outside the authorized scope.
4. The launcher approach is more resilient: it does not depend on Vite configuration presence, content, or version-specific semantics.

## 9. Why Readiness Checker Was Not Broadened to localhost/IPv6 Fallback

1. The canonical design (BOOTSTRAP_CHANGE_DESIGN.md Section 11) specifies frontend readiness on port 3000. It does not require multi-address probing.
2. Broadening the checker would introduce complexity (retry logic, dual-stack probing) without architectural benefit.
3. The launcher should unify its contract: guarantee the binding it requires.
4. IPv6-only environments may exist; the readiness contract should be explicit. Making both sides use `127.0.0.1` ensures deterministic IPv4 loopback binding.
5. No canonical design requirement or proxy routing constraint contradicts explicit IPv4 loopback binding.

## 10. FRC001-FRC010 Test Mapping

| Test ID | Test Function | Verifies | Result |
|---------|---------------|----------|--------|
| FRC001 | `TestFRC001_ProductionFrontendCommandIsNpm` | `process.BackendChildren` frontend entry has `Cmd == "npm"` | PASS |
| FRC002 | `TestFRC002_ProductionFrontendArgs` | Frontend args exactly `["run", "dev", "--", "--host", "127.0.0.1"]` | PASS |
| FRC003 | `TestFRC003_ProductionFrontendWorkDir` | Frontend `WorkDir == "frontend/"` | PASS |
| FRC004 | `TestFRC004_ProductionBackendDefinitionsUnchanged` | All 4 backend children have exact expected `{Label, Port, Cmd, Args, WorkDir}` and count=4 | PASS |
| FRC005 | `TestFRC005_FrontendReadinessProbeTargets127001` | `readiness.GenericEndpointFormat` contains `127.0.0.1` | PASS |
| FRC006 | `TestFRC006_FrontendReadinessPathIsRoot` | `readiness.GenericEndpointFormat` ends with `/` | PASS |
| FRC007 | `TestFRC007_BackendReadinessIsHealth` | `readiness.HealthEndpointFormat` ends with `/health` and contains `127.0.0.1` | PASS |
| FRC008 | `TestFRC008_FrontendDoesNotUseHealthReadiness` | `readiness.GenericEndpointFormat` does not contain `health` | PASS |
| FRC009 | `TestFRC009_NoLocalhostIPv6Fallback` | Frontend args contain `--host 127.0.0.1`, no `localhost`, no `::1`; readiness format also uses `127.0.0.1` without `localhost` | PASS |
| FRC010 | `TestFRC010_LaunchAndReadinessUseSameExplicitHost` | Both frontend args AND readiness format contain `127.0.0.1` | PASS |

All FRC tests inspect the actual production `process.BackendChildren` variable and the exported `readiness.*EndpointFormat` constants. No duplicate child definitions exist in test code.

## 11. Direct Frontend Runtime Proof

### Exact Command

```
cmd /c npm run dev -- --host 127.0.0.1
```
Executed from working directory: `E:\Tech Mahindra\AgriSompu\frontend\`

### Vite Startup Output

```
> agronexus-frontend@0.1.0 dev
> vite --host 127.0.0.1

Re-optimizing dependencies because lockfile has changed

  VITE v5.4.21  ready in 532 ms

  Local:   http://127.0.0.1:3000/
```

### Process Hierarchy (Initial Discovery)

After `Start-Process cmd.exe /c npm run dev -- --host 127.0.0.1`, the initial process-tree inspection identified:

| Process | PID | Role |
|---------|-----|------|
| cmd.exe | 1852 | Parent shell (Start-Process target) |
| node.exe | 19520 | Child process observed during initial process-tree inspection |

At this point the actual Vite dev server process had not yet been directly identified. PID 19520 was a node.exe child observed during the initial process-tree inspection. Its exact role was not directly identified from preserved command-line or port-ownership evidence.

### HTTP Verification

| Property | Value |
|----------|-------|
| HTTP target | `http://127.0.0.1:3000/` |
| HTTP method | GET |
| HTTP response status | **200** |
| Response | OK (Vite served the frontend application) |
| Vite startup confirms | `Local: http://127.0.0.1:3000/` |

### Process Termination — Step 1 (Incomplete)

The initial termination attempt targeted the known process tree:

| PID | Action | Result |
|-----|--------|--------|
| 19520 | `Stop-Process -Force` | Terminated |
| 1852 | `Stop-Process -Force` | Terminated |

**After this first termination attempt, port 3000 was STILL LISTENING.**

### Residual Process Discovery

A subsequent port and process inspection revealed a residual process holding port 3000:

| Property | Value |
|----------|-------|
| Residual listening PID | **1172** |
| Process name | node.exe |
| Command line | `"node" "E:\...\vite\bin\vite.js" --host 127.0.0.1` |
| Parent PID | 4404 (intermediate process, not 1852 or 19520) |

This residual node.exe process (PID 1172), not PID 19520, was the actual persistent Vite dev server. PID 19520 was a node.exe child of PID 1852 whose preserved command line and port ownership were not recorded. PID 1172 remained running after PIDs 19520 and 1852 were terminated. PID 1172's immediate parent was PID 4404. The preserved evidence does not establish the causal mechanism by which PID 1172 survived the initial termination attempt. The initial `Stop-Process` of PID 1852 did not terminate PID 1172.

The manual Start-Process/Stop-Process runtime proof did not exercise the launcher's Windows Job Object supervision path. Therefore the residual PID 1172 does not, by itself, demonstrate a launcher child-supervision defect.

### Process Termination — Step 2 (Residual Cleanup)

| PID | Action | Result |
|-----|--------|--------|
| 1172 | `Stop-Process -Force` | Terminated |

### Port Release — Final

After PID 1172 was separately terminated:

| Check | Result |
|-------|--------|
| Port 3000 after second termination | **RELEASED** (no `LISTENING` entries) |

**FRONTEND_EXPLICIT_IPV4_RUNTIME_PROOF: PASS**

**FINAL_FRONTEND_RUNTIME_PROCESS_CLEANUP: PASS_WITH_ADDITIONAL_RESIDUAL_PROCESS_CLEANUP**

The corrected command (`npm run dev -- --host 127.0.0.1`) results in Vite binding to `127.0.0.1:3000` and serving HTTP successfully. The readiness probe contract (`http://127.0.0.1:3000/`) is satisfied. The process cleanup required two steps: initial termination of the known process tree (PIDs 19520, 1852), then discovery and separate termination of the residual Vite server process (PID 1172) that was not a direct child of the initially terminated tree.

## 12. go test Result

**GO_TEST_ALL: PASS**

All packages passed:
- `github.com/agronexus/launcher/cmd` — PASS (46.930s)
- `github.com/agronexus/launcher/internal/bootstrap` — PASS (2.761s)
- `github.com/agronexus/launcher/internal/database` — PASS (1.866s)
- `github.com/agronexus/launcher/internal/dependencies` — PASS (1.109s)
- `github.com/agronexus/launcher/internal/process` — [no test files]
- `github.com/agronexus/launcher/internal/readiness` — PASS (1.067s)

All 11 FRC tests and all existing D001/D002/V008-V022 tests pass.

## 13. go vet Result

**GO_VET: PASS** — no warnings or errors.

## 14. Windows Build Result

**WINDOWS_GO_BUILD: PASS** — `go build ./cmd/` succeeded with no errors.

No build artifacts were created inside `backend/launcher/cmd/` (all `.go` files only).

## 15. Linux amd64 Cross-Compile Result

**LINUX_AMD64_CROSS_COMPILE: PASS**

Command:
```
GOOS=linux GOARCH=amd64 go build -o C:\Users\thetr\AppData\Local\Temp\opencode\launcher-linux-amd64 ./cmd/
```

Output binary: `C:\Users\thetr\AppData\Local\Temp\opencode\launcher-linux-amd64` (outside repository)
No binary created inside `backend/launcher/cmd/` or any tracked directory.

## 16. git diff --check Result

**GIT_DIFF_CHECK: PASS** — no whitespace errors introduced.

Pre-existing CRLF warnings (unrelated to this correction):
- `backend/auth-service/go.mod` — pre-existing
- `backend/customer-service/cmd/main.go` — pre-existing
- `backend/customer-service/cmd/main_test.go` — pre-existing

## 17. Real DB Before/After

| Property | Before | After |
|----------|--------|-------|
| Size | 307200 bytes | 307200 bytes |
| SHA256 | `4F3F140492CF80FC5C0C818D4A3E5B603F9E2CBE68CC79BF69F9A6F915EC2E4E` | `4F3F140492CF80FC5C0C818D4A3E5B603F9E2CBE68CC79BF69F9A6F915EC2E4E` |

**REAL_DB_UNCHANGED_DURING_CORRECTION: YES**

## 18. Preserved Forensic Workspace Status

| Property | Value |
|----------|-------|
| Path | `.bootstrap-complete-runtime-validation-001/` |
| Status | **EXISTS_UNTOUCHED** |
| Action | Verify existence only — no recursive hash, no execution, no modification |

## 19. Exact Files Modified

| File | Modification |
|------|-------------|
| `backend/launcher/internal/process/child.go` | Changed frontend Args from `["run", "dev"]` to `["run", "dev", "--", "--host", "127.0.0.1"]` |
| `backend/launcher/internal/readiness/checker.go` | Added exported constants `HealthEndpointFormat` and `GenericEndpointFormat` for URL format patterns; functions now reference constants instead of inline strings |
| `backend/launcher/cmd/readiness_contract_test.go` | Rewritten with FRC001-FRC010 tests inspecting production `process.BackendChildren` and `readiness.*EndpointFormat` |

All modified files are within the `backend/launcher/` directory tree.

## 20. Exact Files Created

| File | Purpose |
|------|---------|
| `docs/backend-modernization/validation/BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_001.md` | This correction report |

## 21. Remaining Blockers

| Blocker | Description |
|---------|-------------|
| V006 | Remains NOT_REACHED. Corrected frontend launch contract must be validated in a complete launcher integration test with real services. |
| V007 | Remains NOT_REACHED. Requires same validation as V006. |
| V023-V027 | NOT_REACHED — require independent npm install/marker scenario execution. |
| V028-V033 | NOT_REACHED — require controlled child process/supervision testing. |
| Bootstrap closure | NOT AUTHORIZED. V006/V007/V023-V033 must be resolved before any closure claim. |

## 22. Next Required Gate

```
HUMAN_CHATGPT_BOOTSTRAP_FRONTEND_READINESS_CONTRACT_CORRECTION_REVIEW
```

## 23. Scope Compliance

| Category | Modified By Correction |
|----------|-----------------------|
| Application backend services | NO |
| Frontend source | NO |
| Vite configuration | NO |
| package.json | NO |
| Migrations/Seeds | NO |
| Nginx/proxy configuration | NO |
| Docker configuration | NO |
| Environment configuration | NO |
| Previous validation reports | NO |
| CI/CD configuration | NO |
| Pre-existing tracked modifications | NO (all pre-existing changes unchanged) |
| Preserved forensic workspace | NO (EXISTS_UNTOUCHED) |
| Real database | NO (SHA256 unchanged) |
| Launcher production source | YES (child.go, checker.go — narrow surgical correction only) |
| Launcher test source | YES (readiness_contract_test.go — FRC001-FRC010) |
| Correction report | YES (this file) |

**STOP_CONDITION_TRIGGERED: NO** — All preconditions verified, all phases completed within authorized scope.

## 24. Correction Result Summary

| Metric | Value |
|--------|-------|
| FRONTEND_CONTRACT_DEFECT_CONFIRMED | YES |
| Correction scope | Launcher production source + launcher test source + correction report |
| Unauthorized scope modifications | NONE |
| Real DB SHA256 changed | NO |
| Preserved workspace status | EXISTS_UNTOUCHED |
| Commit created | NO |
| Push performed | NO |
