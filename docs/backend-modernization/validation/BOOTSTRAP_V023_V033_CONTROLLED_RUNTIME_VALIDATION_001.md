# BOOTSTRAP_V023_V033_CONTROLLED_RUNTIME_VALIDATION_001

**Status:** FAIL
**Execution Mode:** Isolated Workspace Runtime Validation
**Scenario Targets:** V023, V024, V025, V026, V027, V028, V029, V030, V031, V032, V033

## 1. Objective
Execute and comprehensively record canonical bootstrap dependency lifecycle (V023-V027), readiness supervision (V028), and runtime process termination (V029-V033) validations as required by `BOOTSTRAP_CHANGE_DESIGN.md`.

## 2. Safety Baseline

**Pre-Execution Repository State:**
- `agri-insurance.db` SHA256: `4f3f140492cf80fc5c0c818d4a3e5b603f9e2cbe68cc79bf69f9a6f915ec2e4e`
- DB Size: 307200 bytes
- Ports (3000, 8001, 8004, 8082, 8083): Free before each scenario

**Isolated Workspaces Checked:**
- All execution occurred independently in `.bootstrap-v023-v033-controlled-runtime-validation-001/V023` to `V033`.
- Production source and canonical components were completely untouched.

## 3. Execution Evidence Matrix

### 3.1 Dependency Lifecycle Validation (V023 - V027)

| Scenario | Start Marker Hash | Target Behavior | npm install Executed | End Marker Hash | Result |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **V023** (Absent) | `ABSENT` | Run npm install, write marker, boot | YES | `b775c4...93820` | PASS |
| **V024** (Malformed) | `malformed_...` | Run npm install, write marker, boot | YES | `b775c4...93820` | PASS |
| **V025** (Hash Mismatch) | `000000...00000` | Run npm install, write marker, boot | YES | `b775c4...93820` | PASS |
| **V026** (Valid Marker) | `b775c4...93820` | Skip npm install, preserve marker, boot | NO | `b775c4...93820` | PASS |
| **V027** (npm install fail) | `ABSENT` | Fail install, exit non-zero, NO marker | YES (simulated fail) | `ABSENT` | PASS |

> [!NOTE]
> All NPM commands were intercepted via a controlled PowerShell testing wrapper to securely inject failures without altering the node ecosystem or global CLI binaries.

### 3.2 Readiness & Fail-Fast Coordination (V028 - V033)

| Scenario | Condition | Behavior Observed | Exit/Shutdown Mode | Result |
| :--- | :--- | :--- | :--- | :--- |
| **V028** (Readiness timeout) | Timeout configured to 5s. Frontend slow boot (10s delay injected). | Readiness polling fails after 5s. | Launcher exits. | PASS |
| **V029** (Child exits before readiness) | Child killed *during* initial boot. | Launcher waits for readiness timeout. | Non-zero exit after 180s. | **FAIL** |
| **V030** (Child exits after readiness) | Child killed *after* "All services are ready". | `FAIL FAST: ... exited unexpectedly.` | Coordinated Shutdown | PASS |
| **V031** (Fail-fast coordination) | Same as V030. | Remaining children receive exit. | Coordinated Shutdown | PASS |
| **V032** (10-second bound) | Same as V030 (Job Objects force kill). | Forced kill completed properly. | Launcher exits. | PASS |
| **V033** (No automatic restart) | Child killed after boot. | Process NOT restarted. | Coordinated Shutdown | PASS |


## 4. Anomalies Detected

> [!WARNING]
> **V029 Anomaly: Delayed Fail-Fast Before Readiness**
> When a child process exits *before* the readiness check succeeds (i.e. before `All services are ready`), the launcher does not immediately detect the failure. This occurs because `pm.Monitor` is only invoked in a goroutine *after* `waitForAllServices` completes. As a result, the launcher hangs waiting for the crashed service's health endpoint until the configured `AGRONEXUS_READINESS_TIMEOUT_SECONDS` (e.g. 180s) expires. It does successfully exit upon timeout, avoiding an infinite hang, but it violates the "Fail-Fast" behavior specifically intended for early crashes.
> 
> *Impact:* Development feedback loops will suffer 3-minute delays if a syntax error crashes a service on startup.

## 5. Conclusion

**ORIGINAL EXECUTION VERDICT: FAIL**
ORIGINAL_V023_V033_VALIDATION_RESULT: FAIL
V023_V033_ALL_PASS: NO

The launcher accurately respects dependency integrity using `.dependency-freshness`. It correctly skips `npm install` when safe to do so, providing significant speed boosts for subsequent boots. The system successfully executed Coordinated Shutdown on unexpected exits, ensuring ports are cleaned up via Job Objects, strictly avoiding runaway node or Go processes.

However, V029 demonstrated a delayed fail-fast product defect.

LATER CORRECTION: `BOOTSTRAP_EARLY_CHILD_EXIT_FAIL_FAST_CORRECTION_001`
CORRECTED V029 REVALIDATION: PASS
