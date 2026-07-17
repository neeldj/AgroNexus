package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agronexus/auth-service/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-key-for-auth-service-test-minimum"

func generateValidToken() string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": "usr-test-001",
		"email":   "test@agronexus.com",
		"role":    "farmer",
	})
	s, _ := token.SignedString([]byte(testJWTSecret))
	return s
}

func TestAuthServiceProtectedRouteMissingToken(t *testing.T) {
	cfg := &config.Config{
		DBPath:    ":memory:",
		JWTSecret: testJWTSecret,
		Port:      "9999",
	}

	router := SetupRouter(cfg)
	ts := httptest.NewServer(router)
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/api/auth/logout", "application/json", nil)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 for missing token, got %d", resp.StatusCode)
	}
}

func TestAuthServiceProtectedRouteInvalidToken(t *testing.T) {
	cfg := &config.Config{
		DBPath:    ":memory:",
		JWTSecret: testJWTSecret,
		Port:      "9999",
	}

	router := SetupRouter(cfg)
	ts := httptest.NewServer(router)
	defer ts.Close()

	req, err := http.NewRequest("POST", ts.URL+"/api/auth/logout", nil)
	if err != nil {
		t.Fatalf("request creation failed: %v", err)
	}
	req.Header.Set("Authorization", "Bearer invalid-token-string")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 for invalid token, got %d", resp.StatusCode)
	}
}

func TestAuthServicePublicRoutesRemainPublic(t *testing.T) {
	cfg := &config.Config{
		DBPath:    ":memory:",
		JWTSecret: testJWTSecret,
		Port:      "9999",
	}

	router := SetupRouter(cfg)
	ts := httptest.NewServer(router)
	defer ts.Close()

	publicPaths := []struct {
		method string
		path   string
	}{
		{"POST", "/api/auth/login"},
		{"POST", "/api/auth/verify-otp"},
		{"POST", "/api/auth/refresh"},
		{"GET", "/health"},
	}

	for _, p := range publicPaths {
		req, err := http.NewRequest(p.method, ts.URL+p.path, nil)
		if err != nil {
			t.Fatalf("request creation failed: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request failed for %s: %v", p.path, err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized {
			t.Errorf("public route %s %s should not return 401", p.method, p.path)
		}
	}
}

func TestAuthServiceValidateRemainsAccessibleWithoutMiddleware(t *testing.T) {
	cfg := &config.Config{
		DBPath:    ":memory:",
		JWTSecret: testJWTSecret,
		Port:      "9999",
	}

	router := SetupRouter(cfg)
	ts := httptest.NewServer(router)
	defer ts.Close()

	req, err := http.NewRequest("GET", ts.URL+"/api/auth/validate", nil)
	if err != nil {
		t.Fatalf("request creation failed: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+generateValidToken())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		t.Error("validate endpoint should not return 401 with valid token (no JWT middleware attached)")
	}
}
