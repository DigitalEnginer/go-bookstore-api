package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author

	if err := json.NewDecoder(r.Body).Decode(&author); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if author.Name == "" {
		http.Error(w, "The 'name' field is required", http.StatusBadRequest)
		return
	}

	author.ID = nextAuthorID
	nextAuthorID++
	authors = append(authors, author)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(author)
}
