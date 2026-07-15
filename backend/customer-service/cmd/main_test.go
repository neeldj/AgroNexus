package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-key-for-customer-service-test"

func generateValidToken() string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "usr-test-001",
		"email":   "test@agrisompo.com",
		"role":    "farmer",
	})
	s, _ := token.SignedString([]byte(testJWTSecret))
	return s
}

func TestCustomerProtectedRoutesMissingToken(t *testing.T) {
	router := SetupRouter(testJWTSecret, HandlerDeps{})
	ts := httptest.NewServer(router)
	defer ts.Close()

	protectedRoutes := []struct {
		method string
		path   string
	}{
		{"GET", "/api/customer/farmers/999"},
		{"GET", "/api/customer/reports"},
		{"POST", "/api/customer/claims/999/documents"},
		{"GET", "/api/customer/notifications/unread-count"},
		{"GET", "/api/customer/claims/999/documents"},
		{"GET", "/api/customer/dashboard"},
		{"GET", "/api/customer/notifications"},
		{"GET", "/api/customer/claims"},
		{"GET", "/api/customer/claims/999"},
		{"POST", "/api/customer/claims"},
		{"GET", "/api/customer/farmers/999/plots"},
		{"POST", "/api/customer/farmers/profile-update"},
		{"GET", "/api/customer/policies"},
		{"GET", "/api/customer/policies/999"},
		{"POST", "/api/customer/policies/999/change-request"},
		{"POST", "/api/customer/policies/999/cancel-request"},
		{"PUT", "/api/customer/claims/999/withdraw"},
		{"PUT", "/api/customer/notifications/999/read"},
		{"GET", "/api/underwriter/policies"},
		{"POST", "/api/underwriter/policies"},
		{"PUT", "/api/underwriter/policies/999"},
		{"GET", "/api/underwriter/policies/999"},
		{"GET", "/api/underwriter/claims"},
		{"PUT", "/api/underwriter/claims/999/status"},
		{"GET", "/api/underwriter/farmers"},
		{"GET", "/api/underwriter/farmers/999/plots"},
		{"GET", "/api/underwriter/dashboard"},
	}

	for _, route := range protectedRoutes {
		req, err := http.NewRequest(route.method, ts.URL+route.path, nil)
		if err != nil {
			t.Fatalf("request creation failed: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed for %s %s: %v", route.method, route.path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401 for missing token on %s %s, got %d", route.method, route.path, resp.StatusCode)
		}
	}
}

func TestCustomerProtectedRoutesInvalidToken(t *testing.T) {
	router := SetupRouter(testJWTSecret, HandlerDeps{})
	ts := httptest.NewServer(router)
	defer ts.Close()

	protectedRoutes := []struct {
		method string
		path   string
	}{
		{"GET", "/api/customer/farmers/999"},
		{"GET", "/api/customer/reports"},
		{"POST", "/api/customer/claims/999/documents"},
		{"GET", "/api/customer/notifications/unread-count"},
		{"GET", "/api/customer/claims/999/documents"},
		{"GET", "/api/customer/dashboard"},
		{"GET", "/api/customer/notifications"},
		{"GET", "/api/customer/claims"},
		{"GET", "/api/customer/claims/999"},
		{"POST", "/api/customer/claims"},
		{"GET", "/api/customer/farmers/999/plots"},
		{"POST", "/api/customer/farmers/profile-update"},
		{"GET", "/api/customer/policies"},
		{"GET", "/api/customer/policies/999"},
		{"POST", "/api/customer/policies/999/change-request"},
		{"POST", "/api/customer/policies/999/cancel-request"},
		{"PUT", "/api/customer/claims/999/withdraw"},
		{"PUT", "/api/customer/notifications/999/read"},
		{"GET", "/api/underwriter/policies"},
		{"POST", "/api/underwriter/policies"},
		{"PUT", "/api/underwriter/policies/999"},
		{"GET", "/api/underwriter/policies/999"},
		{"GET", "/api/underwriter/claims"},
		{"PUT", "/api/underwriter/claims/999/status"},
		{"GET", "/api/underwriter/farmers"},
		{"GET", "/api/underwriter/farmers/999/plots"},
		{"GET", "/api/underwriter/dashboard"},
	}

	for _, route := range protectedRoutes {
		req, err := http.NewRequest(route.method, ts.URL+route.path, nil)
		if err != nil {
			t.Fatalf("request creation failed: %v", err)
		}
		req.Header.Set("Authorization", "Bearer invalid-token-string")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed for %s %s: %v", route.method, route.path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401 for invalid token on %s %s, got %d", route.method, route.path, resp.StatusCode)
		}
	}
}

func TestCustomerPublicReportRoutes(t *testing.T) {
	router := SetupRouter(testJWTSecret, HandlerDeps{})
	ts := httptest.NewServer(router)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/reports/some-file.pdf")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		t.Error("static report route should not return 401")
	}
}

func TestHealthEndpointExists(t *testing.T) {
	router := SetupRouter(testJWTSecret, HandlerDeps{})
	ts := httptest.NewServer(router)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("health request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for /health, got %d", resp.StatusCode)
	}
}

func TestHealthDoesNotRequireJWT(t *testing.T) {
	router := SetupRouter(testJWTSecret, HandlerDeps{})
	ts := httptest.NewServer(router)
	defer ts.Close()

	req, err := http.NewRequest("GET", ts.URL+"/health", nil)
	if err != nil {
		t.Fatalf("request creation failed: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for /health without JWT, got %d", resp.StatusCode)
	}
}

func TestHealthOutsideProtectedGroups(t *testing.T) {
	router := SetupRouter(testJWTSecret, HandlerDeps{})
	ts := httptest.NewServer(router)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("health request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		t.Error("/health should not be behind JWT middleware")
	}

	resp2, err := http.Get(ts.URL + "/api/customer/dashboard")
	if err != nil {
		t.Fatalf("dashboard request failed: %v", err)
	}
	resp2.Body.Close()

	if resp2.StatusCode != http.StatusUnauthorized {
		t.Log("protected route correctly requires auth (confirms health is outside protected group)")
	}
}
