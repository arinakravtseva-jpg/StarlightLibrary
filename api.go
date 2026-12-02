package main

import (
	"encoding/json"
	"net/http"

	"gorm.io/gorm"
)

func BooksJSONHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		switch r.Method {

		case http.MethodGet:
			var books []Book

			result := db.Find(&books)
			if result.Error != nil {
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}

			if err := json.NewEncoder(w).Encode(books); err != nil {
				http.Error(w, "JSON encoding error", http.StatusInternalServerError)
				return
			}

		case http.MethodPost:
			var book Book

			if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			if book.Title == "" || book.Author == "" {
				http.Error(w, "Title and author are required", http.StatusBadRequest)
				return
			}

			if err := CreateBook(db, &book); err != nil {
				http.Error(w, "Book creation error", http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)

			if err := json.NewEncoder(w).Encode(book); err != nil {
				http.Error(w, "JSON encoding error", http.StatusInternalServerError)
				return
			}
		case http.MethodPut:
			id := r.URL.Query().Get("id")

			var book Book

			if err := db.First(&book, id).Error; err != nil {
				http.Error(w, "Book not found", http.StatusNotFound)
				return
			}

			var updatedBook Book

			if err := json.NewDecoder(r.Body).Decode(&updatedBook); err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			if updatedBook.Title == "" || updatedBook.Author == "" {
				http.Error(w, "Title and author are required", http.StatusBadRequest)
				return
			}

			book.Title = updatedBook.Title
			book.Author = updatedBook.Author
			book.Year = updatedBook.Year
			book.Description = updatedBook.Description
			book.Available = updatedBook.Available

			if err := db.Save(&book).Error; err != nil {
				http.Error(w, "Book update error", http.StatusInternalServerError)
				return
			}

			json.NewEncoder(w).Encode(book)

		case http.MethodDelete:
			id := r.URL.Query().Get("id")

			result := db.Delete(&Book{}, id)

			if result.Error != nil {
				http.Error(w, "Book deletion error", http.StatusInternalServerError)
				return
			}

			if result.RowsAffected == 0 {
				http.Error(w, "Book not found", http.StatusNotFound)
				return
			}

			w.WriteHeader(http.StatusNoContent)
		default:
			w.Header().Set("Allow", "GET, POST, PUT, DELETE")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
