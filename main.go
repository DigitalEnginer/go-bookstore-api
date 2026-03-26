package main

import (
	"bookstore/handlers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// Authors routes
	mux.HandleFunc("GET /authors", handlers.GetAuthors)
	mux.HandleFunc("POST /authors", handlers.CreateAuthor)

	// Categories routes
	mux.HandleFunc("GET /categories", handlers.GetCategories)
	mux.HandleFunc("POST /categories", handlers.CreateCategory)

	// Books routes
	mux.HandleFunc("GET /books", handlers.GetBooks)
	mux.HandleFunc("POST /books", handlers.CreateBook)
	mux.HandleFunc("GET /books/{id}", handlers.GetBookByID)
	mux.HandleFunc("PUT /books/{id}", handlers.UpdateBook)
	mux.HandleFunc("DELETE /books/{id}", handlers.DeleteBook)

	fmt.Println("Server is running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Error starting server: ", err)
	}
}
