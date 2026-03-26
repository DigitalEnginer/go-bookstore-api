# Go Bookstore REST API

This is a simple REST API for managing a bookstore, built with standard Go library (`net/http`) using Go 1.22+ routing features. The project uses in-memory storage (slices) without external database dependencies.

## Features
- **Books CRUD**: Create, Read, Update, and Delete books.
- **Authors & Categories**: Endpoints to manage authors and categories.
- **Advanced Features**:
    - Input validation (e.g., required fields, positive price).
    - Pagination (e.g., `?page=1`).
    - Filtering by category (e.g., `?category=Fiction`).

## Project Structure
\`\`\`text
bookstore/
├── main.go
├── models/
│    ├── book.go, author.go, category.go
└── handlers/
├── store.go (In-memory DB)
├── book_handler.go, author_handler.go, category_handler.go
\`\`\`

## How to Run
1. Clone the repository.
2. Navigate to the project folder.
3. Run the server:
   \`\`\`bash
   go run main.go
   \`\`\`
   The server will start on `http://localhost:8080`.