package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"sync"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

type bookStore struct {
	mu    sync.RWMutex
	books []Book
}

func (s *bookStore) create(book Book) Book {
	s.mu.Lock()
	defer s.mu.Unlock()

	book.ID = len(s.books) + 1
	s.books = append(s.books, book)

	return book
}

func (s *bookStore) all() []Book {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return append([]Book{}, s.books...)
}

func (s *bookStore) find(id int) (Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if id < 1 || id > len(s.books) {
		return Book{}, false
	}

	return s.books[id-1], true
}

type bookHandler struct {
	store *bookStore
}

func (h *bookHandler) create(w http.ResponseWriter, r *http.Request) {
	var book *Book

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&book); err != nil || book == nil {
		http.Error(w, "Invalid book JSON", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "Expected one JSON object", http.StatusBadRequest)
		return
	}

	created := h.store.create(*book)
	w.Header().Set("Location", "/books/"+strconv.Itoa(created.ID))
	writeJSON(w, http.StatusCreated, created)
}

func (h *bookHandler) list(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.all())
}

func (h *bookHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	book, found := h.store.find(id)
	if err != nil || !found {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, book)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
