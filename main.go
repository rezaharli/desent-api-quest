package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	token := os.Getenv("STATIC_TOKEN")
	if token == "" {
		log.Fatal("STATIC_TOKEN is required")
	}

	auth := &authGuard{token: token}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/token", auth.issueToken)
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"success":true}`)
	})
	mux.HandleFunc("POST /echo", echo)

	books := &bookHandler{store: &bookStore{}}
	mux.HandleFunc("POST /books", books.create)
	mux.Handle("GET /books", auth.protect(http.HandlerFunc(books.list)))
	mux.HandleFunc("GET /books/{id}", books.get)
	mux.HandleFunc("PUT /books/{id}", books.update)
	mux.HandleFunc("DELETE /books/{id}", books.delete)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func echo(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil || !json.Valid(body) {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
