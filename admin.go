package main

import (
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

func AddBookHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		user, err := GetCurrentUser(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if user.Role != "admin" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		year, err := strconv.Atoi(r.FormValue("year"))
		if err != nil {
			http.Error(w, "Invalid year", http.StatusBadRequest)
			return
		}

		book := Book{
			Title:       r.FormValue("title"),
			Author:      r.FormValue("author"),
			Year:        year,
			Description: r.FormValue("description"),
			Available:   true,
		}

		if book.Title == "" || book.Author == "" || book.Description == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		if err := CreateBook(db, &book); err != nil {
			http.Error(w, "Book creation error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}
