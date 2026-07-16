package middleware

import "testing"

func TestIsOriginAllowed_EmptyOrigin(t *testing.T) {
	if !IsOriginAllowed("") {
		t.Error("empty origin should be allowed (non-browser client)")
	}
}

func TestIsOriginAllowed_Localhost(t *testing.T) {
	cases := []struct {
		origin string
		allow  bool
	}{
		{"http://localhost:3000", true},
		{"http://localhost:3001", true},
		{"http://127.0.0.1:3000", true},
		{"http://127.0.0.1:3001", true},
		{"http://localhost:8080", false},
		{"http://127.0.0.1:9999", false},
		{"http://localhost", false},
		{"http://evil.com?localhost:3000", false},
	}
	for _, c := range cases {
		got := IsOriginAllowed(c.origin)
		if got != c.allow {
			t.Errorf("IsOriginAllowed(%q) = %v, want %v", c.origin, got, c.allow)
		}
	}
}

func TestIsOriginAllowed_TryCloudflare(t *testing.T) {
	cases := []struct {
		origin string
		allow  bool
	}{
		{"https://abc.trycloudflare.com", true},
		{"https://improvements-ellis-hospital-sublime.trycloudflare.com", true},
		{"https://xyz.trycloudflare.com", true},
		{"https://deep-subdomain.a.b.trycloudflare.com", true},
		{"https://abc.trycloudflare.com:443", true},
		{"http://abc.trycloudflare.com", false},
		{"https://trycloudflare.com", false},
		{"https://trycloudflare.com.evil.com", false},
		{"https://eviltrycloudflare.com", false},
		{"https://abc.trycloudflare.com@evil.com", false},
		{"http://abc.trycloudflare.com", false},
		{"https://sub.trycloudflare.com.evil.com", false},
		{"https://sub.trycloudflare.com@evil.com", false},
		{"https://abc.trycloudflare.com/extra", true},
	}
	for _, c := range cases {
		got := IsOriginAllowed(c.origin)
		if got != c.allow {
			t.Errorf("IsOriginAllowed(%q) = %v, want %v", c.origin, got, c.allow)
		}
	}
}

func TestIsOriginAllowed_InvalidURLs(t *testing.T) {
	cases := []string{
		"not a url",
		"://missing-scheme",
		"\x00",
	}
	for _, origin := range cases {
		if IsOriginAllowed(origin) {
			t.Errorf("IsOriginAllowed(%q) should be false for invalid URL", origin)
		}
	}
}
