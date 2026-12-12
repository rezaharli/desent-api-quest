package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequiredBookFields(t *testing.T) {
	store := &bookStore{}
	original := store.create(Book{Title: "Dune", Author: "Frank Herbert", Year: 1965})

	h := &bookHandler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /books", h.create)
	mux.HandleFunc("PUT /books/{id}", h.update)
	mux.HandleFunc("GET /books/{id}", h.get)

	for _, tc := range []struct{ name, body string }{
		{"missing both", `{}`},
		{"missing title", `{"author":"Nobody","year":2000}`},
		{"missing author", `{"title":"No Author Book","year":2000}`},
		{"empty title", `{"title":"","author":"Nobody"}`},
		{"blank author", `{"title":"Book","author":" \t\n"}`},
		{"blank title", `{"title":" \t\n","author":"Nobody"}`},
		{"null title", `{"title":null,"author":"Nobody"}`},
		{"null author", `{"title":"Book","author":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, route := range []struct{ method, path string }{{"POST", "/books"}, {"PUT", "/books/1"}} {
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, httptest.NewRequest(route.method, route.path, strings.NewReader(tc.body)))

				if w.Code != 400 {
					t.Fatalf("%s: status %d, want 400", route.method, w.Code)
				}
			}
		})
	}

	if books := store.all(); len(books) != 1 || books[0] != original {
		t.Fatalf("invalid input changed store: %+v", books)
	}

	for _, id := range []string{"99999", "nonexistent-id-99999"} {
		for _, method := range []string{"GET", "PUT"} {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(method, "/books/"+id, strings.NewReader(`{"title":"Ghost","author":"Nobody","year":2000}`)))

			if w.Code != 404 {
				t.Fatalf("%s %s: status %d, want 404", method, id, w.Code)
			}
		}
	}
}
