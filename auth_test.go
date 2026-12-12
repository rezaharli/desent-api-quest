package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIssueToken(t *testing.T) {
	auth := &authGuard{token: "test-secret"}

	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"valid", `{"username":"admin","password":"password"}`, 200},
		{"wrong password", `{"username":"admin","password":"wrong"}`, 401},
		{"wrong username", `{"username":"other","password":"password"}`, 401},
		{"missing fields", `{}`, 401},
		{"null", `null`, 401},
		{"empty", ``, 400},
		{"malformed", `{`, 400},
		{"wrong type", `{"username":123}`, 400},
		{"trailing JSON", `{} {}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			auth.issueToken(w, httptest.NewRequest("POST", "/auth/token", strings.NewReader(tc.body)))
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d", w.Code, tc.status)
			}

			if tc.status == 200 {
				if strings.TrimSpace(w.Body.String()) != `{"token":"test-secret"}` || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" {
					t.Fatalf("response: %v %s", w.Header(), w.Body.String())
				}
			} else if strings.Contains(w.Body.String(), auth.token) {
				t.Fatal("token leaked")
			}
		})
	}
}

func TestAuthGuard(t *testing.T) {
	for _, tc := range []struct {
		name, token, header string
		status              int
	}{
		{"missing", "test-secret", "", 401},
		{"wrong", "test-secret", "Bearer wrong", 401},
		{"wrong scheme", "test-secret", "Basic test-secret", 401},
		{"valid", "test-secret", "Bearer test-secret", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 2 {
				auth := &authGuard{token: tc.token}
				h := &bookHandler{store: &bookStore{}}
				w := httptest.NewRecorder()

				r := httptest.NewRequest("GET", "/books?page=1&limit=2", nil)
				r.Header.Set("Authorization", tc.header)
				auth.protect(http.HandlerFunc(h.list)).ServeHTTP(w, r)

				if w.Code != tc.status {
					t.Fatalf("status %d, want %d", w.Code, tc.status)
				}

				if tc.status == 401 && w.Header().Get("WWW-Authenticate") != "Bearer" {
					t.Fatal("missing bearer challenge")
				}

				if tc.status == 200 && strings.TrimSpace(w.Body.String()) != "[]" {
					t.Fatalf("body: %s", w.Body.String())
				}
			}
		})
	}
}
