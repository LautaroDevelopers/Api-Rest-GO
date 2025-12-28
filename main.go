package main

import (
	"Api-Rest-books/internal/services"
	"Api-Rest-books/internal/store"
	"Api-Rest-books/internal/transport"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {

	// Connect to the database SQLite
	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create table if not exists
	q := `
	CREATE TABLE IF NOT EXISTS books (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		author TEXT NOT NULL
	)
	`
	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	// Inyect initial data
	bookStore := store.NewStore(db)
	bookService := services.NewStore(bookStore)
	bookHandler := transport.NewBookHandler(bookService)

	// Setup HTTP routes
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	// Start the server
	fmt.Println("Server is running on port 8080")
	fmt.Println("API Endpoints:")
	fmt.Println("GET    /books         - Get all books")
	fmt.Println("POST   /books         - Create a new book")
	fmt.Println("GET    /books/{id}    - Get a book by ID")
	fmt.Println("PUT    /books/{id}    - Update a book by ID")
	fmt.Println("DELETE /books/{id}    - Delete a book by ID")

	// Start the server
	log.Fatal(http.ListenAndServe(":8080", nil))
}
