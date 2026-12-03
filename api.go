package main

import (
	"encoding/json"
	"log"
	"net/http"

	"gorm.io/gorm"
)

func BooksJSONHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			user, err := GetCurrentUser(db, r)
			if err != nil {
				log.Println("API: unauthorized access attempt")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if user.Role != "admin" {
				log.Println("API: forbidden access attempt by", user.Login)
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}

		switch r.Method {
		case http.MethodGet:
			var books []Book

			if err := db.Find(&books).Error; err != nil {
				log.Println("API: failed to load books:", err)
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}

			if err := json.NewEncoder(w).Encode(books); err != nil {
				log.Println("API: JSON encoding failed:", err)
				http.Error(w, "JSON encoding error", http.StatusInternalServerError)
				return
			}

		case http.MethodPost:
			var book Book

			if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
				log.Println("API: invalid JSON:", err)
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			if book.Title == "" || book.Author == "" {
				log.Println("API: book title and author are required")
				http.Error(w, "Title and author are required", http.StatusBadRequest)
				return
			}

			if err := CreateBook(db, &book); err != nil {
				log.Println("API: book creation failed:", err)
				http.Error(w, "Book creation error", http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)

			if err := json.NewEncoder(w).Encode(book); err != nil {
				log.Println("API: JSON encoding failed:", err)
			}

		case http.MethodPut:
			id := r.URL.Query().Get("id")

			var book Book

			if err := db.First(&book, id).Error; err != nil {
				log.Println("API: book not found:", err)
				http.Error(w, "Book not found", http.StatusNotFound)
				return
			}

			var updatedBook Book

			if err := json.NewDecoder(r.Body).Decode(&updatedBook); err != nil {
				log.Println("API: invalid JSON:", err)
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			if updatedBook.Title == "" || updatedBook.Author == "" {
				log.Println("API: book title and author are required")
				http.Error(w, "Title and author are required", http.StatusBadRequest)
				return
			}

			book.Title = updatedBook.Title
			book.Author = updatedBook.Author
			book.Year = updatedBook.Year
			book.Description = updatedBook.Description
			book.Available = updatedBook.Available

			if err := db.Save(&book).Error; err != nil {
				log.Println("API: book update failed:", err)
				http.Error(w, "Book update error", http.StatusInternalServerError)
				return
			}

			if err := json.NewEncoder(w).Encode(book); err != nil {
				log.Println("API: JSON encoding failed:", err)
			}

		case http.MethodDelete:
			id := r.URL.Query().Get("id")

			result := db.Delete(&Book{}, id)

			if result.Error != nil {
				log.Println("API: book deletion failed:", result.Error)
				http.Error(w, "Book deletion error", http.StatusInternalServerError)
				return
			}

			if result.RowsAffected == 0 {
				log.Println("API: book not found for deletion")
				http.Error(w, "Book not found", http.StatusNotFound)
				return
			}

			w.WriteHeader(http.StatusNoContent)

		default:
			w.Header().Set("Allow", "GET, POST, PUT, DELETE")
			log.Println("API: method not allowed:", r.Method)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
