package main

import (
	"encoding/json"
	"net/http"

	"gorm.io/gorm"
)

func BooksJSONHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var books []Book

		result := db.Find(&books)
		if result.Error != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(books); err != nil {
			http.Error(w, "JSON encoding error", http.StatusInternalServerError)
			return
		}
	}
}
