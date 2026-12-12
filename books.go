package main

import "sync"

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

type bookStore struct {
	books  []Book
	nextID int
	mu     sync.RWMutex
}

func (s *bookStore) create(book Book) Book {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	book.ID = s.nextID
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

	for _, book := range s.books {
		if book.ID == id {
			return book, true
		}
	}

	return Book{}, false
}

func (s *bookStore) update(id int, book Book) (Book, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.books {
		if s.books[i].ID == id {
			book.ID = id
			s.books[i] = book
			return book, true
		}
	}

	return Book{}, false
}

func (s *bookStore) delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.books {
		if s.books[i].ID == id {
			s.books = append(s.books[:i], s.books[i+1:]...)
			return true
		}
	}

	return false
}
