package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORS(t *testing.T) {
	app := router(nil, []byte("test-secret-at-least-32-characters"), "https://shop.example.com")
	tests := []struct {
		name, method, origin, requestMethod string
		wantStatus                          int
		allow                               bool
	}{
		{"allowed preflight", http.MethodOptions, "https://shop.example.com", "POST", http.StatusNoContent, true},
		{"unknown preflight", http.MethodOptions, "https://evil.example.com", "POST", http.StatusForbidden, false},
		{"near match preflight", http.MethodOptions, "https://shop.example.com.evil.example", "POST", http.StatusForbidden, false},
		{"allowed request", http.MethodGet, "https://shop.example.com", "", http.StatusOK, true},
		{"unknown request", http.MethodGet, "https://evil.example.com", "", http.StatusOK, false},
		{"same origin request", http.MethodGet, "", "", http.StatusOK, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, "/api/health", nil)
			if tt.origin != "" {
				request.Header.Set("Origin", tt.origin)
			}
			if tt.requestMethod != "" {
				request.Header.Set("Access-Control-Request-Method", tt.requestMethod)
				request.Header.Set("Access-Control-Request-Headers", "authorization,content-type,idempotency-key")
			}
			response := httptest.NewRecorder()
			app.ServeHTTP(response, request)
			if response.Code != tt.wantStatus {
				t.Fatalf("status %d, want %d", response.Code, tt.wantStatus)
			}
			if got := response.Header().Get("Access-Control-Allow-Origin"); (got == tt.origin && got != "") != tt.allow {
				t.Fatalf("unexpected allow origin %q", got)
			}
			if !strings.Contains(response.Header().Get("Vary"), "Origin") {
				t.Fatal("missing Vary: Origin")
			}
			if tt.allow && tt.requestMethod != "" {
				for _, header := range []string{"Authorization", "Content-Type", "Idempotency-Key"} {
					if !strings.Contains(response.Header().Get("Access-Control-Allow-Headers"), header) {
						t.Errorf("missing allowed header %s", header)
					}
				}
				if !strings.Contains(response.Header().Get("Access-Control-Allow-Methods"), "POST") {
					t.Error("POST missing from preflight")
				}
			}
		})
	}
}
func TestAllowedOriginValidation(t *testing.T) {
	for _, value := range []string{"", "https://shop.example.com", "http://localhost:5173"} {
		if err := validateAllowedOrigin(value); err != nil {
			t.Errorf("valid origin %q: %v", value, err)
		}
	}
	for _, value := range []string{"*", "null", "https://*.example.com", "https://shop.example.com/", "https://shop.example.com/path", "https://shop.example.com?key=value", "https://user:pass@shop.example.com", "ftp://shop.example.com"} {
		if err := validateAllowedOrigin(value); err == nil {
			t.Errorf("accepted invalid origin %q", value)
		}
	}
}
