package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestBookSearchAndPagination(t *testing.T) {
	store := &bookStore{}

	for _, author := range []string{"George Orwell", "Aldous Huxley", "George Orwell", "Frank Herbert", "George Orwell"} {
		store.create(Book{Title: "Book", Author: author})
	}

	h := &bookHandler{store: store}
	auth := &authGuard{token: "test-token"}
	handler := auth.protect(http.HandlerFunc(h.list))

	for _, tc := range []struct {
		name, query string
		ids         []int
	}{
		{"all", "", []int{1, 2, 3, 4, 5}},
		{"author", "?author=George%20Orwell", []int{1, 3, 5}},
		{"case sensitive", "?author=george%20orwell", []int{}},
		{"no match", "?author=Nobody", []int{}},
		{"first page", "?page=1&limit=2", []int{1, 2}},
		{"second page", "?page=2&limit=2", []int{3, 4}},
		{"last page", "?page=3&limit=2", []int{5}},
		{"empty page", "?page=4&limit=2", []int{}},
		{"filter before pagination", "?author=George%20Orwell&page=2&limit=2", []int{5}},
		{"limit only", "?limit=2", []int{1, 2}},
		{"page only", "?page=1", []int{1, 2, 3, 4, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/books"+tc.query, nil)
			r.Header.Set("Authorization", "Bearer test-token")

			handler.ServeHTTP(w, r)

			var books []Book
			if err := json.Unmarshal(w.Body.Bytes(), &books); err != nil || w.Code != 200 || books == nil {
				t.Fatalf("response: %d %s, %v", w.Code, w.Body.String(), err)
			}

			ids := []int{}
			for _, book := range books {
				ids = append(ids, book.ID)
			}

			if !slices.Equal(ids, tc.ids) {
				t.Fatalf("IDs %v, want %v", ids, tc.ids)
			}
		})
	}
	for _, query := range []string{"?page=0", "?page=-1", "?page=x", "?page=", "?limit=0", "?limit=-1", "?limit=x", "?limit=", "?page=9223372036854775808", "?page=9223372036854775807&limit=2"} {
		t.Run(query, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/books"+query, nil)
			r.Header.Set("Authorization", "Bearer test-token")

			handler.ServeHTTP(w, r)

			if w.Code != 400 {
				t.Fatalf("status %d, want 400", w.Code)
			}
		})
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/books?page=1&limit=2", nil))
	if w.Code != 401 {
		t.Fatalf("missing token: %d, want 401", w.Code)
	}

	if books := store.all(); len(books) != 5 || books[1].Author != "Aldous Huxley" {
		t.Fatal("query changed store")
	}
}
