package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestBooks(t *testing.T) {
	h := &bookHandler{store: &bookStore{}}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /books", h.create)
	mux.HandleFunc("GET /books", h.list)
	mux.HandleFunc("GET /books/{id}", h.get)

	for _, tc := range []struct {
		name, method, path, body, want string
		status                         int
	}{
		{"empty list", "GET", "/books", "", `[]`, 200},
		{"create", "POST", "/books", `{"id":99,"title":"Dune","author":"Frank Herbert","year":1965}`, `{"id":1,"title":"Dune","author":"Frank Herbert","year":1965}`, 201},
		{"second book", "POST", "/books", `{"title":"Neuromancer","author":"William Gibson","year":1984}`, `{"id":2,"title":"Neuromancer","author":"William Gibson","year":1984}`, 201},
		{"read", "GET", "/books/1", "", `{"id":1,"title":"Dune","author":"Frank Herbert","year":1965}`, 200},
		{"list", "GET", "/books", "", `[{"id":1,"title":"Dune","author":"Frank Herbert","year":1965},{"id":2,"title":"Neuromancer","author":"William Gibson","year":1984}]`, 200},
		{"missing", "GET", "/books/999", "", "", 404},
		{"invalid ID", "GET", "/books/invalid", "", "", 404},
		{"zero ID", "GET", "/books/0", "", "", 404},
		{"empty body", "POST", "/books", "", "", 400},
		{"null", "POST", "/books", "null", "", 400},
		{"array", "POST", "/books", "[]", "", 400},
		{"invalid year", "POST", "/books", `{"year":"bad"}`, "", 400},
		{"trailing JSON", "POST", "/books", `{} {}`, "", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))

			if w.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body.String())
			}

			if tc.want != "" && (strings.TrimSpace(w.Body.String()) != tc.want || w.Header().Get("Content-Type") != "application/json") {
				t.Fatalf("response: %v %s", w.Header(), w.Body.String())
			}

			if tc.status == 201 {
				var book Book

				if err := json.Unmarshal(w.Body.Bytes(), &book); err != nil {
					t.Fatal(err)
				}

				if w.Header().Get("Location") == "" {
					t.Fatal("missing Location")
				}
			}
		})
	}
}

func TestBookStoreConcurrent(t *testing.T) {
	store := &bookStore{}
	var wg sync.WaitGroup

	for range 50 {
		wg.Go(func() {
			created := store.create(Book{Title: "Dune"})
			if got, found := store.find(created.ID); !found || got != created {
				t.Error("created book missing")
			}

			store.all()
		})
	}
	wg.Wait()

	books := store.all()
	if len(books) != 50 {
		t.Fatalf("got %d books, want 50", len(books))
	}

	books[0].Title = "Changed"
	if got, _ := store.find(1); got.Title != "Dune" {
		t.Fatal("list exposes store memory")
	}
}
