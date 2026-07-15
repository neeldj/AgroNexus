package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agrisompo/analytics-service/internal/handlers"
	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-key-for-analytics-service-test"

func generateValidToken() string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "usr-test-001",
		"email":   "test@agrisompo.com",
		"role":    "farmer",
	})
	s, _ := token.SignedString([]byte(testJWTSecret))
	return s
}

func TestAnalyticsProtectedRoutesMissingToken(t *testing.T) {
	handler := handlers.NewAnalyticsHandler(nil)
	router := SetupRouter(testJWTSecret, handler)
	ts := httptest.NewServer(router)
	defer ts.Close()

	protectedRoutes := []struct {
		method string
		path   string
	}{
		{"GET", "/api/dashboard"},
		{"GET", "/api/policies"},
		{"GET", "/api/policies/999"},
		{"GET", "/api/overview"},
		{"GET", "/api/filter-options"},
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

func TestAnalyticsProtectedRoutesInvalidToken(t *testing.T) {
	handler := handlers.NewAnalyticsHandler(nil)
	router := SetupRouter(testJWTSecret, handler)
	ts := httptest.NewServer(router)
	defer ts.Close()

	protectedRoutes := []struct {
		method string
		path   string
	}{
		{"GET", "/api/dashboard"},
		{"GET", "/api/policies"},
		{"GET", "/api/policies/999"},
		{"GET", "/api/overview"},
		{"GET", "/api/filter-options"},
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

func TestAnalyticsPublicHealthRoute(t *testing.T) {
	handler := handlers.NewAnalyticsHandler(nil)
	router := SetupRouter(testJWTSecret, handler)
	ts := httptest.NewServer(router)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		t.Error("health route should not return 401")
	}
}
