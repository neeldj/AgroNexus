# Incident Recovery Guide — AgroNexus

## Incident Categories

### 1. Service Crash

**Symptoms**: Service process exits unexpectedly, launcher reports child exit

**Diagnosis**:
1. Check launcher logs: `launcher.log`
2. Check service logs (structured JSON on stdout/stderr)
3. Look for non-zero exit codes

**Recovery**:
1. Launcher automatically restarts crashed services (if configured)
2. If launcher also crashed: restart launcher
3. Check for underlying cause (port conflict, DB corruption, OOM)
4. Monitor after restart

### 2. Readiness Failure

**Symptoms**: `/ready` endpoint returns 503

**Diagnosis**:
1. Check service logs for DB connection errors
2. Verify DB file exists and is accessible
3. Check disk space
4. Verify DB_PATH environment variable

**Recovery**:
1. Restart the affected service
2. If DB is corrupted, restore from backup
3. If DB_PATH is wrong, correct environment and restart

### 3. Database Integrity Failure

**Symptoms**: Launcher reports "BOOTSTRAP INTEGRITY FAILURE"

**Diagnosis**:
1. Launcher checks migration checksums and seed checksums
2. Log will indicate which checksum mismatched

**Recovery**:
1. Unrecoverable without reseeding. Options:
   a. `--reset` flag: Destroys and recreates database from scratch
   b. `--adopt-legacy` flag: If migrating from pre-migration system
2. Restore from known-good database backup
3. Verify database state after recovery

### 4. Authentication Failures

**Symptoms**: Users cannot log in, tokens rejected

**Diagnosis**:
1. Check auth-service logs for JWT validation errors
2. Verify JWT_SECRET matches across services
3. Check if JWT_SECRET was rotated

**Recovery**:
1. Ensure all services use the same JWT_SECRET
2. Restart all services after secret change
3. Users must re-authenticate after JWT_SECRET rotation

### 5. Port Conflicts

**Symptoms**: Service fails to start with "address already in use"

**Diagnosis**:
1. `netstat -ano | findstr :PORT`
2. Identify the process holding the port

**Recovery**:
1. Kill the conflicting process
2. Or change the service port via environment variable
3. Update Nginx config if port changed

## Emergency Contacts

- DevOps: First-response
- Backend lead: Database/Security escalation
- Infrastructure: Nginx/TLS escalation

## Post-Incident

1. Document root cause
2. Add monitoring alert if applicable
3. Update runbook if new failure mode discovered
