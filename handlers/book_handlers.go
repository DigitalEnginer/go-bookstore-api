package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// POST /books
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if book.Title == "" || book.AuthorID == 0 || book.CategoryID == 0 {
		http.Error(w, "Fields title, author_id, and category_id are required", http.StatusBadRequest)
		return
	}
	if book.Price <= 0 {
		http.Error(w, "Price must be greater than 0", http.StatusBadRequest)
		return
	}

	book.ID = nextBookID
	nextBookID++
	books = append(books, book)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)
}

// GET /books
func GetBooks(w http.ResponseWriter, r *http.Request) {
	categoryQuery := r.URL.Query().Get("category")
	pageQuery := r.URL.Query().Get("page")

	filteredBooks := []models.Book{}
	var targetCatID int

	if categoryQuery != "" {
		for _, c := range categories {
			if c.Name == categoryQuery {
				targetCatID = c.ID
				break
			}
		}
	}

	for _, b := range books {
		if categoryQuery != "" && b.CategoryID != targetCatID {
			continue
		}
		filteredBooks = append(filteredBooks, b)
	}

	page := 1
	if p, err := strconv.Atoi(pageQuery); err == nil && p > 0 {
		page = p
	}
	limit := 2
	start := (page - 1) * limit
	end := start + limit

	if start > len(filteredBooks) {
		start = len(filteredBooks)
	}
	if end > len(filteredBooks) {
		end = len(filteredBooks)
	}

	pagedBooks := filteredBooks[start:end]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pagedBooks)
}

// GET /books/{id}
func GetBookByID(w http.ResponseWriter, r *http.Request) {
	// Gorilla Mux способ получения параметров из URL
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	for _, b := range books {
		if b.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(b)
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}

// PUT /books/{id}
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	var updatedData models.Book
	if err := json.NewDecoder(r.Body).Decode(&updatedData); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	for i, b := range books {
		if b.ID == id {
			books[i].Title = updatedData.Title
			books[i].Price = updatedData.Price
			books[i].AuthorID = updatedData.AuthorID
			books[i].CategoryID = updatedData.CategoryID

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(books[i])
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}

// DELETE /books/{id}
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Book not found", http.StatusNotFound)
}
