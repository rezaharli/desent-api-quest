package main

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type bookHandler struct {
	store *bookStore
}

func (h *bookHandler) create(w http.ResponseWriter, r *http.Request) {
	book, ok := decodeBook(w, r)
	if !ok {
		return
	}

	created := h.store.create(*book)

	w.Header().Set("Location", "/books/"+strconv.Itoa(created.ID))
	writeJSON(w, http.StatusCreated, created)
}

func (h *bookHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	book, ok := decodeBook(w, r)
	if !ok {
		return
	}

	updated, found := h.store.update(id, *book)
	if !found {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *bookHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || !h.store.delete(id) {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *bookHandler) list(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	books := h.store.all()

	if author := params.Get("author"); author != "" {
		filtered := books[:0]
		for _, book := range books {
			if book.Author == author {
				filtered = append(filtered, book)
			}
		}
		books = filtered
	}

	if params.Has("page") || params.Has("limit") {
		page, limit := 1, 20

		var err error
		if params.Has("page") {
			page, err = strconv.Atoi(params.Get("page"))
			if err != nil || page < 1 {
				http.Error(w, "page must be a positive integer", http.StatusBadRequest)
				return
			}
		}

		if params.Has("limit") {
			limit, err = strconv.Atoi(params.Get("limit"))
			if err != nil || limit < 1 {
				http.Error(w, "limit must be a positive integer", http.StatusBadRequest)
				return
			}
		}

		if page-1 > math.MaxInt/limit {
			http.Error(w, "Pagination offset is too large", http.StatusBadRequest)
			return
		}

		start := min((page-1)*limit, len(books))
		books = books[start:]
		books = books[:min(limit, len(books))]
	}

	writeJSON(w, http.StatusOK, books)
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

func decodeBook(w http.ResponseWriter, r *http.Request) (*Book, bool) {
	var book *Book

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&book); err != nil || book == nil {
		http.Error(w, "Invalid book JSON", http.StatusBadRequest)
		return nil, false
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "Expected one JSON object", http.StatusBadRequest)
		return nil, false
	}

	if strings.TrimSpace(book.Title) == "" || strings.TrimSpace(book.Author) == "" {
		http.Error(w, "title and author are required", http.StatusBadRequest)
		return nil, false
	}

	return book, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
