package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBookUpdateAndDelete(t *testing.T) {
	store := &bookStore{}
	for range 3 {
		store.create(Book{Title: "Dune", Author: "Frank Herbert", Year: 1965})
	}

	h := &bookHandler{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /books/{id}", h.update)
	mux.HandleFunc("DELETE /books/{id}", h.delete)
	mux.HandleFunc("GET /books/{id}", h.get)

	updated := `{"id":2,"title":"Dune (Updated)","author":"Frank Herbert","year":1965}`
	for _, tc := range []struct {
		name, method, path, body, want string
		status                         int
	}{
		{"update", "PUT", "/books/2", `{"id":999,"title":"Dune (Updated)","author":"Frank Herbert","year":1965}`, updated, 200},
		{"read update", "GET", "/books/2", "", updated, 200},
		{"invalid JSON", "PUT", "/books/2", `{`, "", 400},
		{"null", "PUT", "/books/2", `null`, "", 400},
		{"trailing JSON", "PUT", "/books/2", `{} {}`, "", 400},
		{"invalid update unchanged", "GET", "/books/2", "", updated, 200},
		{"delete", "DELETE", "/books/2", "", "", 204},
		{"deleted", "GET", "/books/2", "", "", 404},
		{"repeat delete", "DELETE", "/books/2", "", "", 404},
		{"update deleted", "PUT", "/books/2", `{"title":"Ghost","author":"Nobody","year":2000}`, "", 404},
		{"update missing", "PUT", "/books/999", `{"title":"Ghost","author":"Nobody","year":2000}`, "", 404},
		{"invalid ID", "PUT", "/books/invalid", `{}`, "", 404},
		{"delete missing", "DELETE", "/books/999", "", "", 404},
		{"delete invalid ID", "DELETE", "/books/invalid", "", "", 404},
		{"unaffected ID", "GET", "/books/3", "", `{"id":3,"title":"Dune","author":"Frank Herbert","year":1965}`, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body.String())
			}
			if tc.want != "" && strings.TrimSpace(w.Body.String()) != tc.want {
				t.Fatalf("body %s, want %s", w.Body.String(), tc.want)
			}
			if tc.status == 204 && w.Body.Len() != 0 {
				t.Fatal("204 response has a body")
			}
		})
	}

	store.delete(3)
	if created := store.create(Book{Title: "New"}); created.ID != 4 {
		t.Fatalf("ID reused: %d", created.ID)
	}

	remaining := store.all()
	if len(remaining) != 2 || remaining[0].ID != 1 || remaining[1].ID != 4 {
		t.Fatalf("remaining books: %+v", remaining)
	}
}
