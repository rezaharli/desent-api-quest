package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEcho(t *testing.T) {
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"message":"hello","number":42,"nested":{"key":"val"}}`, 200},
		{`{}`, 200},
		{`{"large":9007199254740993}`, 200},
		{`[true,null,"hello"]`, 200},
		{`42`, 200},
		{`null`, 200},
		{``, 400},
		{`{"broken":`, 400},
		{`{} {}`, 400},
	} {
		t.Run(tc.body, func(t *testing.T) {
			w := httptest.NewRecorder()
			echo(w, httptest.NewRequest("POST", "/echo", strings.NewReader(tc.body)))
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d", w.Code, tc.status)
			}
			if tc.status == 200 && (w.Body.String() != tc.body || w.Header().Get("Content-Type") != "application/json") {
				t.Fatalf("unexpected response: %v %s", w.Header(), w.Body.String())
			}
		})
	}
}
