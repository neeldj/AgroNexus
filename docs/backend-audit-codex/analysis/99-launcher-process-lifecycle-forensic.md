# Forensic Analysis: Launcher Process Lifecycle / Port Conflict

## Objective

Determine the root cause of the observed port conflict after a successful acceptance test run: `listen tcp :8001: bind: address already in use` (and the same for ports 8004, 8082, 8083, 3000).

---

## 1. How START_AGRONEXUS.bat launches the application

**File:** `START_AGRONEXUS.bat` (lines 31–55)

The batch file is a thin wrapper:
1. Validates `go` and `npm` are on PATH.
2. Builds `backend\launcher\bin\agronexus-launcher.exe` from source if not present (lines 34–46).
3. Executes the launcher binary (line 50). All arguments are forwarded.
4. Propagates the launcher exit code (line 55).

The batch file does NOT start any service directly. It delegates entirely to the Go launcher.

---

## 2. How the Go launcher starts child processes

**File:** `backend/launcher/cmd/main.go` (lines 331–338)

```go
pm := process.NewManager(repoRoot)
if err := pm.StartAll(); err != nil {
    pm.ShutdownAll()
    return exitFailure
}
```

**File:** `backend/launcher/internal/process/child.go` (lines 11–47)

`StartAll()` iterates over five `ChildDefinition` entries and calls `startChild()` for each:

| Label             | Port | Command     | Args                        | WorkDir                    |
|-------------------|------|-------------|-----------------------------|----------------------------|
| auth-service      | 8001 | `go`        | `run ./cmd/`                | `backend/auth-service/`    |
| customer-service  | 8004 | `go`        | `run ./cmd/`                | `backend/customer-service/`|
| analytics-service | 8082 | `go`        | `run ./cmd/`                | `backend/analytics-service/`|
| gis-report-service| 8083 | `go`        | `run ./cmd/`                | `backend/gis-report-service/`|
| frontend          | 3000 | `npm`       | `run dev -- --host 127.0.0.1`| `frontend/`               |

**Critical pattern:** All four Go services are started via `go run ./cmd/`. The launcher tracks only the `go` process — NOT the compiled binary that `go run` spawns as a child. Similarly, the frontend is started via `npm run dev`, which spawns `node.exe` running Vite. The launcher tracks only the `npm` (or `node`) process.

**Windows `startChild` implementation:** `backend/launcher/internal/process/manager_windows.go` (lines 116–166)

```go
cmd := exec.Command(def.Cmd, def.Args...)
cmd.SysProcAttr = &syscall.SysProcAttr{
    CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
}
// ... pipes ...
cmd.Start()
assignToJob(cmd)  // <-- called AFTER cmd.Start()
```

---

## 3. Windows Job Object usage

**File:** `backend/launcher/internal/process/manager_windows.go` (lines 55–93)

The `init()` function creates a named job object `"AgroNexusLauncherJob"` with `KILL_ON_JOB_CLOSE` (0x00002000).

**File:** `backend/launcher/internal/process/manager_windows.go` (lines 95–113)

Each child is assigned via `assignToJob(cmd)`, which opens the child's process handle with `PROCESS_ALL_ACCESS` and calls `AssignProcessToJobObject`.

### Critical flaw: assignment timing

`assignToJob()` is called AFTER `cmd.Start()`. For `go run ./cmd/`:

1. `cmd.Start()` starts the `go` process.
2. `assignToJob()` assigns the `go` process to the job.
3. `go run` compiles and spawns the service binary as a child of `go`.

The compiled binary is created AFTER step 2, so it SHOULD inherit job membership by default on Windows. However, there is a microscopic race window: if `go run` manages to spawn its child between steps 1 and 2, that child would NOT be in the job.

For `npm run dev`:
1. `cmd.Start()` starts npm (node.exe).
2. `assignToJob()` assigns npm to the job.
3. npm processes package.json and spawns `node.exe` running Vite.

The Vite process is created after step 2, so it SHOULD inherit job membership. However, npm on Windows may use `cmd.exe` as an intermediary for lifecycle scripts, and `cmd.exe` may create child processes that escape job membership depending on the Windows version and configuration.

---

## 4. Are all child processes attached to the Job Object?

**NO — not reliably.**

**Problem A: `go run` creates a two-level process tree.**

The actual service binary (the TCP listener holding the port) is a GRANDCHILD of the launcher:
```
Launcher → go.exe → service-binary.exe
```

Only the `go.exe` process is explicitly assigned via `assignToJob()`. The service binary depends on default Windows inheritance. Reproducible evidence that this can fail:
- User reports show orphaned processes holding all five ports after shutdown.
- If all binaries were reliably killed by `KILL_ON_JOB_CLOSE`, the ports would have been released.

**Problem B: npm creates a multi-level process tree.**
```
Launcher → npm.cmd/node.exe → node.exe (vite) → ...
```

Each intermediate layer adds a point where job membership can be lost. On Windows, npm.cmd typically runs under `cmd.exe`, which creates another process layer.

**Problem C: Silent fallback when job creation fails.**

`init()` (`manager_windows.go:55-93`) sets `globalJobHandle` to 0 if:
- `CreateJobObjectW` fails (line 68)
- `SetInformationJobObject` fails (line 86)

When `globalJobHandle == 0`, `assignToJob()` (`manager_windows.go:95`) silently returns without assigning any process. The launcher continues running with no job protection at all. All children and grandchildren become orphans on shutdown.

This failure is only logged as `[launcher] Warning: ...` — it does not prevent the launcher from starting services.

**Problem D: Named job object handle sharing.**

The job is named `"AgroNexusLauncherJob"`. If any other process on the system opens the same named job, `CloseHandle()` in the launcher would not be the last handle, and `KILL_ON_JOB_CLOSE` would NOT fire. This is especially relevant if a previous launcher instance created the job and terminated abruptly, leaving the job object in a stale state.

---

## 5. Does npm → node → Vite create detached processes?

**CONFIRMED: indirect detach risk.**

From `frontend/package.json`:
```json
"dev": "vite"
```

The launcher runs `npm run dev -- --host 127.0.0.1`. npm processes the script and calls `vite`. The Vite dev server runs as a Node.js child process.

Evidence from `frontend-output.txt` shows Vite was running on `http://localhost:3000/` — indicating it was started MANUALLY, not through the launcher (the launcher would pass `--host 127.0.0.1`, changing Vite's host binding and output).

However, even when started via the launcher, the npm → node → Vite process chain creates a multi-level tree. When `Process.Kill()` is called on the npm process, the node/Vite child can survive because:

- `Process.Kill()` terminates only the immediate process (`TerminateProcess` on Windows).
- The child becomes an orphan, reparented to the Windows process subsystem.
- If the child is NOT in the Job Object (due to timing, breakaway, or `globalJobHandle == 0`), it survives indefinitely.

---

## 6. Can child processes escape the Job Object?

**POTENTIAL RISK: Yes, through multiple mechanisms.**

1. **Timing race:** If a child spawns its own child BEFORE the parent is assigned to the job, the grandchild is not in the job. The window is small but real — `cmd.Start()` returns as soon as CreateProcess succeeds, and `assignToJob()` happens immediately after. For `go run`, the compilation takes time, so the binary is likely spawned after assignment. For npm, the chain is faster.

2. **`CREATE_BREAKAWAY_FROM_JOB`:** Any process in the chain can create a child with `CREATE_BREAKAWAY_FROM_JOB`. This requires the job to have `JOB_OBJECT_LIMIT_BREAKAWAY_OK` set, which the launcher does NOT set. However, if a process creates a child with `CREATE_BREAKAWAY_FROM_JOB` without the flag set, the call fails — but not all callers check for failure.

3. **`CREATE_NEW_PROCESS_GROUP` flag:** The launcher sets `CREATE_NEW_PROCESS_GROUP` on all children. This flag creates a new process group but does NOT affect job membership. It is used for Ctrl+C handling, not for detaching from the job.

4. **Named job handle leak:** The job is named. If a child process (or any process on the system) opens the job object, the handle count increases. `KILL_ON_JOB_CLOSE` fires only when the LAST handle is closed.

---

## 7. Does the launcher detect already-running services before starting new ones?

**NO.**

There is NO pre-flight port check in:
- `main.go`
- `manager.go`
- `manager_windows.go`
- `child.go`
- `checker.go` (readiness package)

The `ValidatePortRelease` function at `checker.go:67-80` is called ONLY after shutdown (line 407 of main.go) and is advisory — it logs a warning but does not take action.

The only port detection is passive: when a child process starts and tries to `bind()` to its port, the OS returns `EADDRINUSE`. The process exits, the launcher detects the unexpected child exit via the Monitor goroutine, and enters fail-fast shutdown.

This means the launcher always attempts to start all 5 children before discovering that ports are occupied, wasting time and potentially creating partial state.

---

## 8. Is there any graceful shutdown mechanism?

**PARTIAL — with significant gaps.**

**Shutdown triggers:**
1. **SIGINT/SIGTERM received** → `BoundedShutdown()` then exit (line 388).
2. **Child exits unexpectedly during readiness check** → `ShutdownAll()` then immediate exit (line 366).
3. **Readiness check timeout** → `ShutdownAll()` then immediate exit (line 371).
4. **Child exits unexpectedly during ready state** → `BoundedShutdown()` then exit (line 388).

**Shutdown flow on Windows:**
```go
func (m *Manager) BoundedShutdown() {
    m.killAll()           // Process.Kill() on immediate children only
    if globalJobHandle != 0 {
        windows.CloseHandle(globalJobHandle)  // KILL_ON_JOB_CLOSE
    }
}
```

**Gaps:**

1. **`killAll()` kills only immediate children** (`manager.go:88-97`). It calls `Process.Kill()` on each tracked `*Child`. The grandchild processes (actual Go service binary, Vite server) are NOT tracked and NOT killed directly.

2. **No recursive tree killing.** There is no `taskkill /T` equivalent, no `wmci` enumeration of child processes, and no process group termination.

3. **Job handle close may not be the last handle** (named job issue above).

4. **`ForceKill()` after `BoundedShutdown()` is redundant** (`main.go:399-403`). By the time `ForceKill()` runs, `killAll()` has already called `Process.Kill()` on each child and the job handle has been closed. Dead processes cannot be killed again.

5. **The 10-second wait after `BoundedShutdown()`** (`main.go:390-404`) waits for already-dead processes. This time could be better spent verifying port release and retrying.

6. **`ValidatePortRelease` at line 406-409 is advisory only.** Ports still in use are logged as a warning but no action is taken.

7. **`ShutdownAll()` skips the 10-second wait entirely** (fail-fast path returns immediately). Processes may not have fully terminated before the launcher exits.

---

## 9. How should the launcher behave if ports are already occupied?

The current behavior:
1. Attempts to start all 5 children.
2. Each child that tries to bind to an occupied port fails with `EADDRINUSE`.
3. The failed child exits.
4. The Monitor goroutine detects the unexpected exit.
5. Launcher calls `ShutdownAll()` (fail-fast).
6. Launcher exits with code 1.

This is the CORRECT fail-fast behavior — but only after wasting startup time. An **ideal** behavior would be:
1. Check all ports BEFORE starting any child.
2. If any port is occupied, log all occupied ports and exit immediately without starting anything.
3. Provide an option to kill existing processes.

---

## 10. Root Cause Determination

### Primary Root Cause

**C1 — Acceptance test left orphaned processes (IMMEDIATE CAUSE)**

Evidence:
- `auth-output.txt` shows the auth service accepting requests from `09:14` through `09:23+`.
- `frontend-output.txt` shows Vite running on `localhost:3000` (NOT `127.0.0.1:3000`, confirming it was started manually, not via the launcher).
- All four Go services and the frontend were started as independent processes (not through the launcher).
- When the user stopped the acceptance test, cleanup was incomplete — some or all of these processes survived as orphans.
- When `START_AGRONEXUS.bat` was run later, these orphaned processes still held ports 8001, 8004, 8082, 8083, 3000, causing `bind: address already in use`.

The acceptance test (`PASS_2D_RUNTIME_ACCEPTANCE_TESTING.md`) documented a **PASS** result but did NOT document a shutdown/cleanup procedure. The individual service processes were started manually (likely in separate terminal windows or via a script with output redirection to `*-output.txt` / `*-error.txt` files).

### Secondary Root Cause

**C2 — Launcher shutdown cannot reliably terminate descendant processes (DESIGN WEAKNESS)**

Even if the launcher had been used, four design flaws would make it unreliable for process lifecycle management:

| Flaw | File | Line(s) | Detail |
|------|------|---------|--------|
| **F1** | `manager.go` | 88–97 | `killAll()` calls `Process.Kill()` on immediate children only — does NOT recursively kill process trees. Grandchildren (actual Go binary from `go run`, Vite from npm) survive. |
| **F2** | `manager_windows.go` | 55–93 | Job Object creation failures result in `globalJobHandle = 0` and silent fallback to no job protection. All processes become orphans on shutdown. |
| **F3** | `manager_windows.go` | 95–113 | `assignToJob()` runs after `cmd.Start()`, creating a timing window where grandchildren can be created without job membership. Named job `"AgroNexusLauncherJob"` can have stale handles from previous launcher instances, preventing `KILL_ON_JOB_CLOSE`. |
| **F4** | `main.go` | 406–409 | `ValidatePortRelease` after shutdown is advisory only — does not actively clean up orphaned processes. |

### Contributing Factors

- **CF1** — No pre-flight port check (`main.go:331-338` starts children before verifying ports are free).
- **CF2** — `router.Run()` in three of four Go services (customer, analytics, GIS) has no signal handling — they do not respond to SIGTERM/SIGINT for graceful shutdown (only auth-service handles signals at `auth-service/cmd/main.go:36-38`).
- **CF3** — The `go run ./cmd/` pattern means the launcher tracks the build tool, not the actual service — a fragile indirection.

### Sequence of Events

```
Time    Event
────    ─────
T0      Acceptance test starts. Services launched manually
        (not via launcher). One terminal/script per service.
        go run ./cmd/       → auth-service binds :8001
        go run ./cmd/       → customer-service binds :8004
        go run ./cmd/       → analytics-service binds :8082
        go run ./cmd/       → gis-report-service binds :8083
        npm run dev         → Vite binds :3000

T1      Tests execute successfully (09:14–09:23).
        PASS_2D_RUNTIME_ACCEPTANCE_TESTING.md documents PASS.

T2      Test ends. User stops terminals or scripts.
        Cleanup is incomplete:
        - Some services survive as orphans.
        - Output redirect files (*-output.txt, *-error.txt)
          capture logs but do NOT manage process lifetime.

T3      User runs START_AGRONEXUS.bat.
        Launcher builds (if needed), starts execution.
        Launcher starts auth-service via `go run ./cmd/`.
        auth-service fails: "listen tcp :8001: bind:
        address already in use" (orphan from T0 holds port).
        Launcher continues starting remaining children.
        Each fails with the same bind error on its port.

T4      Launcher detects child exits via Monitor goroutine.
        Enters fail-fast: ShutdownAll() → Process.Kill()
        on immediate children → CloseHandle(globalJobHandle).
        Returns exit code 1.

T5      User sees "Launcher exited with code 1".
        Five "address already in use" errors in output.
        netstat confirms all ports occupied.
```

### Reproducibility

**HIGH** — The scenario is deterministic:

1. Start the five services manually (or via any method that bypasses the launcher's Job Object).
2. Terminate the starter without properly killing the service processes.
3. Run `START_AGRONEXUS.bat` → all five `bind: address already in use` errors.

Also reproducible with the launcher alone (C2):

1. Run `START_AGRONEXUS.bat` once (success).
2. Force-kill the launcher with `taskkill /F` (or Ctrl+C if it doesn't propagate correctly).
3. Run `START_AGRONEXUS.BAT` again → port conflicts expected because:
   - `Process.Kill()` from `killAll()` may not execute (if killed before reaching shutdown code).
   - Job Object `KILL_ON_JOB_CLOSE` may not fire on abrupt termination.
   - Grandchildren survive as orphans.

### Severity

**HIGH** — A blocked startup is a total system outage for the platform. If this occurs in production after a deployment restart or crash recovery, the system cannot recover without manual intervention (killing orphaned processes).

---

## Recommended Fix (High-Level Only — NOT to be implemented)

1. **Add pre-flight port check** — Before `StartAll()`, probe all ports. If any is occupied, log all occupied ports and exit immediately without starting any process. Optionally add a `--force` flag to kill the occupying processes.

2. **Replace `go run` with pre-built binaries** — Build Go services separately and have the launcher invoke the compiled binaries directly (`./bin/auth-service.exe`, etc.). This eliminates the `go` → binary indirection and ensures the launcher tracks the actual TCP listener.

3. **Implement recursive process tree termination** — Before `Process.Kill()` on the immediate child, enumerate and kill all descendant processes (e.g., `taskkill /T /PID <pid>` on Windows).

4. **Fix Job Object init to abort on failure** — If `CreateJobObject` or `SetInformationJobObject` fails, the launcher should refuse to start services rather than running without job protection.

5. **Add active post-shutdown port release** — After shutdown, if `ValidatePortRelease` detects held ports, retry with escalating force (e.g., wait → retry → `taskkill /F /PID` → log unresolvable ports).

6. **Add signal handling to all Go services** — Three of four backend services lack `os/signal` handling (customer-service, analytics-service, gis-report-service). Adding SIGTERM/SIGINT handlers with `server.Shutdown()` would allow the launcher to send graceful shutdown signals to children before resorting to `Process.Kill()`.

---

## Evidence Summary

| Evidence | Path | Key Finding |
|----------|------|-------------|
| Batch wrapper | `START_AGRONEXUS.bat` | Delegates entirely to launcher binary |
| Launcher main | `backend/launcher/cmd/main.go` | Starts 5 children, fail-fast + bounded shutdown |
| Child definitions | `backend/launcher/internal/process/child.go` | All Go services via `go run ./cmd/` |
| Windows process manager | `backend/launcher/internal/process/manager_windows.go` | Job Object with KILL_ON_JOB_CLOSE, assignToJob after Start |
| Shutdown kills immediate only | `backend/launcher/internal/process/manager.go:88-97` | Process.Kill() on tracked children only |
| No pre-flight port check | `backend/launcher/cmd/main.go:331` | Children started before verifying ports |
| Post-shutdown port validation advisory | `backend/launcher/cmd/main.go:406-409` | Logs warning, takes no action |
| Job Object init failure = silent fallback | `backend/launcher/internal/process/manager_windows.go:55-93` | globalJobHandle==0 disables all job protection |
| Named job object | `backend/launcher/internal/process/manager_windows.go:57` | `"AgroNexusLauncherJob"` — can have stale handles |
| Auth service has signal handling | `backend/auth-service/cmd/main.go:36-38` | Listens for SIGINT/SIGTERM |
| Customer service lacks signal handling | `backend/customer-service/cmd/main.go:54` | `router.Run(":8004")` with no signal handler |
| Analytics service lacks signal handling | `backend/analytics-service/cmd/main.go:37` | `router.Run(...)` with no signal handler |
| GIS service lacks signal handling | `backend/gis-report-service/cmd/main.go:39` | `router.Run(...)` with no signal handler |
| Frontend package.json | `frontend/package.json:7` | `"dev": "vite"` |
| Acceptance test report | `docs/backend-audit-codex/validation/PASS_2D_RUNTIME_ACCEPTANCE_TESTING.md` | Tests passed, no shutdown/cleanup documented |
| Auth runtime log | `auth-output.txt` | Service responding at 09:14 through 09:23+ |
| Frontend runtime log | `frontend-output.txt` | Vite on `localhost:3000` (manual start, not launcher) |
| EFC fail-fast test | `backend/launcher/cmd/early_fail_fast_test.go` | Tests verify fail-fast on child exit |
| Readiness contract | `backend/launcher/cmd/readiness_contract_test.go` | Verifies frontend uses npm, port 3000, 127.0.0.1 |

---

## NOT VERIFIED Items

The following could not be confirmed without runtime observation:

- Whether the Job Object `KILL_ON_JOB_CLOSE` actually terminates all grandchildren at shutdown on this specific Windows version.
- Whether `go run` spawns the binary before or after `assignToJob()` in practice (timing depends on compilation cache).
- Whether npm on this system uses `cmd.exe` intermediate processes that could break job membership.
- Whether `CreateJobObjectW` actually succeeds on the test system (no warning was observed, but we cannot confirm the log was checked).

---

*Analysis performed as part of the six-pass forensic backend audit. No code was modified. No fixes were implemented.*
