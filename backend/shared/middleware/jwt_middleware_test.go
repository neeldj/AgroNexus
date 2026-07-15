package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

const testSecret = "test-secret-key-minimum-256-bits-length-required!"

func generateTestToken(claims jwt.MapClaims) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := token.SignedString([]byte(testSecret))
	return s
}

func setupTestContext(method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(method, path, nil)
	return c, w
}

func TestValidToken(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-123",
		"email":   "test@example.com",
		"role":    "farmer",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	handlerCalled := false
	middleware(c)
	if !c.IsAborted() {
		handlerCalled = true
	}

	assert.True(t, handlerCalled, "handler should be called for valid token")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestValidTokenContextPopulation(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, _ := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-456",
		"email":   "farmer@test.com",
		"role":    "underwriter",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	userID, _ := c.Get("user_id")
	email, _ := c.Get("email")
	role, _ := c.Get("role")

	assert.Equal(t, "usr-456", userID)
	assert.Equal(t, "farmer@test.com", email)
	assert.Equal(t, "underwriter", role)
}

func TestMissingAuthorizationHeader(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "missing authorization header")
}

func TestEmptyAuthorizationHeader(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")
	c.Request.Header.Set("Authorization", "")

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "missing authorization header")
}

func TestBearerWithNoToken(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")
	c.Request.Header.Set("Authorization", "Bearer")

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid authorization header format")
}

func TestMalformedAuthorizationScheme(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")
	c.Request.Header.Set("Authorization", "Basic dXNlcjpwYXNz")

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid authorization header format")
}

func TestMalformedToken(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")
	c.Request.Header.Set("Authorization", "Bearer invalid-jwt")

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid or expired token")
}

func TestInvalidSignature(t *testing.T) {
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-123",
		"email":   "test@example.com",
		"role":    "farmer",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})

	middleware2 := JWTMiddleware("different-secret-key-that-will-cause-mismatch!")
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware2(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid or expired token")
}

func TestExpiredToken(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-123",
		"email":   "test@example.com",
		"role":    "farmer",
		"exp":     time.Now().Add(-1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid or expired token")
}

func TestMissingUserID(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"email": "test@example.com",
		"role":  "farmer",
		"exp":   time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMissingEmail(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-123",
		"role":    "farmer",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMissingRole(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-123",
		"email":   "test@example.com",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestEmptyUserID(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "",
		"email":   "test@example.com",
		"role":    "farmer",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestEmptyEmail(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-123",
		"email":   "",
		"role":    "farmer",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestEmptyRole(t *testing.T) {
	middleware := JWTMiddleware(testSecret)
	c, w := setupTestContext("GET", "/api/test")

	token := generateTestToken(jwt.MapClaims{
		"user_id": "usr-123",
		"email":   "test@example.com",
		"role":    "",
		"exp":     time.Now().Add(1 * time.Hour).Unix(),
	})
	c.Request.Header.Set("Authorization", "Bearer "+token)

	middleware(c)

	assert.True(t, c.IsAborted())
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
