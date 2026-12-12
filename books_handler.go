package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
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

	return book, true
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
