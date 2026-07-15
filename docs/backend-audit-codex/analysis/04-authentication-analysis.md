# Authentication Flow Reconstruction & Password Security Analysis

## Part A — Authentication Flow Reconstruction

STEP: AUTH-STEP-001 (Registration & Password Persistence)
SOURCE_SYMBOL: `models.HashPassword` / `models.CreateUserRequest`
INPUT: `email`, `password`, `role`
SECURITY_DECISION: Validate password min length (8), hash with bcrypt cost 12.
OUTPUT: Hashed password
NEXT_STEP: Database insertion
EVIDENCE: `backend/auth-service/internal/models/user.go` defines `HashPassword` and struct tags. However, `grep` confirms these are never called by any handler in the application. Registration/persistence is NOT VERIFIED in source code.

STEP: AUTH-STEP-002 (Login Request)
SOURCE_SYMBOL: `AuthHandler.Login`
INPUT: `models.LoginRequest` (email, password)
SECURITY_DECISION: Ensure valid JSON binding.
OUTPUT: Email and Password passed to authentication service.
NEXT_STEP: AUTH-STEP-003
EVIDENCE: `backend/auth-service/internal/handlers/auth_handler.go:Login`

STEP: AUTH-STEP-003 (User Lookup)
SOURCE_SYMBOL: `AuthService.AuthenticateUser`
INPUT: `email`
SECURITY_DECISION: Look up user in `users` table. If not found, return generic "invalid email or password" to prevent enumeration.
OUTPUT: `models.User` or error.
NEXT_STEP: AUTH-STEP-004
EVIDENCE: `backend/auth-service/internal/services/auth_service.go:AuthenticateUser`

STEP: AUTH-STEP-004 (Password Verification)
SOURCE_SYMBOL: `User.CheckPassword`
INPUT: Plaintext `password`, stored `PasswordHash`
SECURITY_DECISION: Compare bcrypt hash.
OUTPUT: Boolean success/failure.
NEXT_STEP: AUTH-STEP-005
EVIDENCE: `backend/auth-service/internal/models/user.go:CheckPassword` called by `AuthenticateUser`. Returns generic error on failure.

STEP: AUTH-STEP-005 (OTP Requirement & Generation)
SOURCE_SYMBOL: `AuthService.GenerateOTP`
INPUT: `userID`, `email`
SECURITY_DECISION: Generate a 6-digit code.
OUTPUT: OTP string.
NEXT_STEP: AUTH-STEP-006
EVIDENCE: `backend/auth-service/internal/handlers/auth_handler.go:Login` always generates OTP on successful password validation. `auth_service.go:GenerateOTP` calls `models.GenerateOTP()`.

STEP: AUTH-STEP-006 (OTP Persistence & Delivery)
SOURCE_SYMBOL: `AuthService.GenerateOTP`
INPUT: OTP `code`
SECURITY_DECISION: Store OTP in `otps` table with a 5-minute expiration.
OUTPUT: Log output.
NEXT_STEP: AUTH-STEP-007
EVIDENCE: `auth_service.go:GenerateOTP` executes `INSERT INTO otps` and uses `log.Printf` to simulate delivery (POC).

STEP: AUTH-STEP-007 (OTP Verification Request)
SOURCE_SYMBOL: `AuthHandler.VerifyOTP`
INPUT: `models.OTPVerifyRequest` (email, OTP)
SECURITY_DECISION: Bind JSON, lookup user by email, pass to verification service.
OUTPUT: user struct, OTP code.
NEXT_STEP: AUTH-STEP-008
EVIDENCE: `backend/auth-service/internal/handlers/auth_handler.go:VerifyOTP`

STEP: AUTH-STEP-008 (OTP Verification)
SOURCE_SYMBOL: `AuthService.VerifyOTP`
INPUT: `userID`, `otpCode`
SECURITY_DECISION: Query most recent OTP. Check expiration, used flag, and exact string match. Update `used = true`.
OUTPUT: Boolean validity.
NEXT_STEP: AUTH-STEP-009
EVIDENCE: `backend/auth-service/internal/services/auth_service.go:VerifyOTP`

STEP: AUTH-STEP-009 (Token Generation & Response)
SOURCE_SYMBOL: `AuthService.GenerateTokenPair`
INPUT: `models.User`
SECURITY_DECISION: Generate refresh token (7 days) and JWT access token (15 mins) using `HS256`. Store refresh token in database.
OUTPUT: JSON response containing tokens.
NEXT_STEP: AUTH-STEP-010
EVIDENCE: `auth_service.go:GenerateTokenPair` and `createAccessToken`. `auth_handler.go:VerifyOTP` responds with JSON. Client storage assumptions NOT VERIFIED.

STEP: AUTH-STEP-010 (Token Presentation & Validation)
SOURCE_SYMBOL: `middleware.JWTMiddleware` / `AuthService.ValidateToken`
INPUT: `Authorization` header
SECURITY_DECISION: Ensure `Bearer ` format. Validate `HS256` signature and expiration.
OUTPUT: `models.TokenClaims`
NEXT_STEP: AUTH-STEP-011
EVIDENCE: `backend/auth-service/internal/middleware/jwt_middleware.go` and `auth_service.go:ValidateToken`.

STEP: AUTH-STEP-011 (Identity Extraction & Request Context)
SOURCE_SYMBOL: `middleware.JWTMiddleware`
INPUT: `models.TokenClaims`
SECURITY_DECISION: Set `user_id`, `email`, and `role` into `gin.Context`.
OUTPUT: Context values.
NEXT_STEP: AUTH-STEP-012
EVIDENCE: `jwt_middleware.go:50-52`.

STEP: AUTH-STEP-012 (Protected Handler Execution)
SOURCE_SYMBOL: `AuthHandler.Logout`
INPUT: `gin.Context`
SECURITY_DECISION: Read `user_id` from context to invalidate session refresh tokens.
OUTPUT: Success response.
NEXT_STEP: Terminal
EVIDENCE: `backend/auth-service/internal/handlers/auth_handler.go:Logout` (This is the only endpoint protected by `JWTMiddleware` according to Pass 1).

## Part B — Password Security

- **hashing algorithm**: bcrypt
- **parameters/cost**: 12 (Hardcoded in `HashPassword`)
- **salt behavior**: Generated automatically by bcrypt
- **plaintext exposure**: Prevented in JSON serialization (`json:"-"`), not logged during processing.
- **validation**: `CreateUserRequest` specifies `binding:"required,min=8"`, but the struct is unused. Real validation NOT VERIFIED.
- **minimum/maximum length**: Minimum 8 (in unused struct tags). Enforced in practice: NOT VERIFIED.
- **complexity if present**: None found in code.
- **normalization**: None found.
- **password reset**: NOT VERIFIED (No endpoints found).
- **password change**: NOT VERIFIED (No endpoints found).
- **account enumeration**: Mitigated. `AuthenticateUser` returns a generic "invalid email or password" error whether the user was not found or the password was incorrect.
- **brute-force protection**: NOT VERIFIED (No login attempt tracking or account lockouts found).
- **login rate limiting**: NOT VERIFIED (No rate limiting middleware found).
- **authentication event logging**: Exists. `auth_handler.go` and `auth_service.go` log attempts, database errors, and verification successes/failures using standard `log.Printf`.

## Part C — JWT Forensics

SIGNING_ALGORITHM: HS256
SIGNING_KEY_SOURCE: `as.jwtSecret` (from `JWT_SECRET` in environment/`.env`)
DEFAULT_KEY_BEHAVIOR: Hardcoded fallback `"agrisompo-platform-secret-key-minimum-256-bits-length-required"` in `config.go`
KEY_STRENGTH_ASSUMPTIONS: Relies on length/entropy of the secret key string.
CLAIMS_TYPE: `jwt.MapClaims`
SUBJECT: NOT VERIFIED (No "sub" claim exists)
USER_ID_CLAIM: `user_id`
ROLE_CLAIM: `role`
ISSUER: NOT VERIFIED (No "iss" claim exists)
AUDIENCE: NOT VERIFIED (No "aud" claim exists)
ISSUED_AT: `iat` (time.Now().Unix())
NOT_BEFORE: NOT VERIFIED (No "nbf" claim exists)
EXPIRATION: `exp` (time.Now().Add(15 * time.Minute).Unix())
ACCESS_TOKEN_LIFETIME: 15 minutes
REFRESH_TOKEN_EXISTENCE: Yes (`models.GenerateRefreshToken()`)
REFRESH_TOKEN_PERSISTENCE: Yes (persisted in `refresh_tokens` table)
REFRESH_TOKEN_ROTATION: No (Refresh token remains the same upon use in `RefreshAccessToken`)
REFRESH_TOKEN_REUSE_DETECTION: No (Not rotated, so reuse is normal until expiry/revocation)
REVOCATION: Yes (Refresh tokens can be revoked via `InvalidateSession`)
LOGOUT: Yes (Logout sets `revoked = true` for refresh tokens)
SESSION_INVALIDATION: Yes (Refresh tokens revoked; access tokens remain valid until expiry)

| Validation Property | Token Generation | Token Validation | Enforced | Evidence | Risk |
|---|---|---|---|---|---|
| Signature Verification | HS256 `token.SignedString` | `jwt.ParseWithClaims` | YES | `auth_service.go:ValidateToken` | Low |
| Algorithm Restriction | `HS256` explicitly used | `token.Method != jwt.SigningMethodHS256` | YES | `auth_service.go:ValidateToken` | Low |
| Algorithm-Confusion Resistance | Key used explicitly | Strict check `HS256` | YES | `auth_service.go:ValidateToken` | Low |
| Expiration | `exp` set to +15 mins | Validated automatically | YES | `auth_service.go:ValidateToken` | Low |
| Issuer | NONE | NONE | NO | `auth_service.go` | Potential Risk (Cross-environment misuse) |
| Audience | NONE | NONE | NO | `auth_service.go` | Potential Risk (Cross-app misuse) |
| Required Claims | `user_id`, `email`, `role` | Checked manually in code | YES | `auth_service.go:ValidateToken` | Low |
| Malformed Token | N/A | `jwt.ParseWithClaims` / len check | YES | `jwt_middleware.go` | Low |
| Missing Token | N/A | Auth Header check | YES | `jwt_middleware.go` | Low |
| Bearer Parsing | Returns `TokenType: "Bearer"` | Split on `"Bearer "` | YES | `jwt_middleware.go` | Low |
| Identity Extraction | Extracted from user | Claims read and mapped | YES | `jwt_middleware.go` | Low |
| Context Propagation | N/A | Set into `gin.Context` | YES | `jwt_middleware.go:50-52` | Low |

### Middleware Mapping
- `middleware.JWTMiddleware` is ONLY mapped to **ROUTE-011** (`POST /api/auth/logout`) in `backend/auth-service/cmd/main.go`.
- **ROUTE-010** (`GET /api/auth/validate`) performs inline extraction and validation (does not use `JWTMiddleware`).
- No APIs are publicly exposed by `JWTMiddleware` other than logout in the auth service. Other services' middlewares are NOT VERIFIED in this file.
