# OTP/MFA Forensic State Machine & Storage Design Analysis

## Part D — OTP/MFA Forensic State Machine

GENERATION_FUNCTION: `models.GenerateOTP()`
RANDOMNESS_SOURCE: `crypto/rand.Read`
OTP_LENGTH: 6
OTP_CHARACTER_SPACE: Numeric (`100000` to `999999`)
APPROXIMATE_ENTROPY: ~19.9 bits (10^6 combinations)
STORAGE_TABLE: `otps`
STORAGE_COLUMN: `code`
STORAGE_FORMAT: Plaintext
EXPIRATION_FIELD: `expires_at`
EXPIRATION_DURATION: 5 minutes
EXPIRATION_ENFORCEMENT: Enforced via `otp.IsExpired()` in `AuthService.VerifyOTP`
USER_BINDING: `user_id` column
PURPOSE_BINDING: None verified (implicitly for login)
SESSION_OR_CHALLENGE_BINDING: None verified
ATTEMPT_COUNTER: Not tracked
ATTEMPT_LIMIT: None verified
RESEND_LIMIT: None verified
RESEND_COOLDOWN: None verified
OLD_OTP_INVALIDATION: No explicit invalidation of older unexpired OTPs upon generation of a new one.
SUCCESS_INVALIDATION: Yes (`UPDATE otps SET used = true`)
SINGLE_USE_ENFORCEMENT: Yes (`otp.IsUsed()` check)
CONCURRENT_VALID_OTPS: Yes (older OTPs are not invalidated, though only the most recently created OTP can be verified due to `ORDER BY created_at DESC LIMIT 1`).
CONCURRENT_VERIFICATION_RISK: High. Verification uses a non-transactional `SELECT` followed by an `UPDATE`. Concurrent requests could verify the same OTP simultaneously before the `used = true` flag is committed.
LOGGING_EXPOSURE: Yes (`log.Printf("🔐 OTP for %s: %s (expires in 5 minutes)", email, code)`).
API_RESPONSE_EXPOSURE: No.

### Actual OTP Transitions

STATE: INITIAL
EVENT: GenerateOTP
GUARD: Valid user login credentials.
DATABASE_OPERATION: `INSERT INTO otps`
NEXT_STATE: PENDING
ATOMIC: No
EVIDENCE: `auth_service.go:GenerateOTP` (Lines 77-84)

STATE: PENDING
EVENT: VerifyOTP (Success)
GUARD: `!IsExpired()`, `!IsUsed()`, `Code == otpCode`
DATABASE_OPERATION: `UPDATE otps SET used = true`
NEXT_STATE: VERIFIED
ATOMIC: No (Race condition: `SELECT` then `UPDATE` outside a transaction)
EVIDENCE: `auth_service.go:VerifyOTP` (Lines 104, 117-133)

STATE: PENDING
EVENT: VerifyOTP (Failure - code mismatch)
GUARD: `Code != otpCode`
DATABASE_OPERATION: None
NEXT_STATE: PENDING
ATOMIC: N/A
EVIDENCE: `auth_service.go:VerifyOTP` (Lines 127-129)

STATE: PENDING
EVENT: Time passes > 5 minutes
GUARD: `IsExpired()` becomes true
DATABASE_OPERATION: None
NEXT_STATE: EXPIRED
ATOMIC: N/A
EVIDENCE: `models.otp.go:IsExpired`

## Part E — OTP Storage Design Analysis

| Design | Offline DB Compromise | Low-Entropy Resistance | Verification Cost | Operational Complexity | Suitability |
|---|---|---|---|---|---|
| PLAINTEXT | Vulnerable (OTPs readable) | N/A | Very Low | Very Low | Unsuitable (Current Design) |
| BCRYPT | Resistant | Vulnerable (6 digits easily brute-forced) | High (DoS risk during login) | Low | Unsuitable for 6-digit OTP |
| ARGON2ID | Resistant | Vulnerable (6 digits easily brute-forced) | High (DoS risk during login) | Low | Unsuitable for 6-digit OTP |
| SHA-256 | Vulnerable (Rainbow tables exist for 6 digits) | Vulnerable | Low | Low | Unsuitable |
| HMAC-SHA-256 WITH SERVER-SIDE PEPPER/SECRET | Resistant | Resistant (Secret prevents offline cracking) | Low | Medium (Requires secret management) | Suitable |
| OTHER KEYED HASH DESIGN IF APPROPRIATE | N/A | N/A | N/A | N/A | N/A |

RECOMMENDED_OTP_VERIFICATION_DESIGN: HMAC-SHA-256 WITH SERVER-SIDE PEPPER/SECRET
WHY: A 6-digit OTP contains insufficient entropy to resist offline cracking if hashed without a secret key (using fast hashes like SHA-256). Using slow password hashes (like bcrypt) introduces a significant Denial-of-Service (DoS) risk, as an attacker can repeatedly send invalid OTPs causing high CPU load. HMAC-SHA-256 with a server-managed secret prevents offline database attacks while remaining computationally cheap to verify.
THREAT_MODEL_ASSUMPTIONS: The application-level secret/pepper is securely managed (e.g., in `.env` or a secret manager) and is not compromised alongside the database. Rate limiting is necessary in addition to this hashing strategy to prevent online brute-force attacks against the 6-digit code space.
