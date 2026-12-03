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
func EditBookHandler(db *gorm.DB) http.HandlerFunc {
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

		id, err := strconv.ParseUint(r.FormValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "Invalid book ID", http.StatusBadRequest)
			return
		}

		year, err := strconv.Atoi(r.FormValue("year"))
		if err != nil {
			http.Error(w, "Invalid year", http.StatusBadRequest)
			return
		}

		updatedBook := Book{
			Title:       r.FormValue("title"),
			Author:      r.FormValue("author"),
			Year:        year,
			Description: r.FormValue("description"),
			Available:   true,
		}

		if updatedBook.Title == "" || updatedBook.Author == "" || updatedBook.Description == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		if err := UpdateBook(db, uint(id), updatedBook); err != nil {
			http.Error(w, "Book update error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func DeleteBookHandler(db *gorm.DB) http.HandlerFunc {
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

		id, err := strconv.ParseUint(r.FormValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "Invalid book ID", http.StatusBadRequest)
			return
		}

		if err := DeleteBook(db, uint(id)); err != nil {
			http.Error(w, "Book deletion error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func AddUserHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin, err := GetCurrentUser(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if admin.Role != "admin" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		login := r.FormValue("login")
		password := r.FormValue("password")
		role := r.FormValue("role")

		if login == "" || password == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}
		if role != "client" && role != "admin" {
			http.Error(w, "Invalid role", http.StatusBadRequest)
			return
		}

		hashedPassword, err := HashPassword(password)
		if err != nil {
			http.Error(w, "Password error", http.StatusInternalServerError)
			return
		}

		newUser := User{
			Login:    login,
			Password: hashedPassword,
			Role:     role,
		}

		if err := CreateUser(db, &newUser); err != nil {
			http.Error(w, "User creation error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func EditUserHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin, err := GetCurrentUser(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if admin.Role != "admin" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		id, err := strconv.ParseUint(r.FormValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		existingUser, err := GetUser(db, uint(id))
		if err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		login := r.FormValue("login")
		role := r.FormValue("role")

		if login == "" || (role != "client" && role != "admin") {
			http.Error(w, "Invalid user data", http.StatusBadRequest)
			return
		}

		if existingUser.ID == admin.ID && role != admin.Role {
			http.Error(w, "You cannot change your own role", http.StatusForbidden)
			return
		}

		updatedUser := User{
			Login:    login,
			Password: existingUser.Password,
			Role:     role,
		}

		newPassword := r.FormValue("password")
		if newPassword != "" {
			updatedUser.Password, err = HashPassword(newPassword)
			if err != nil {
				http.Error(w, "Password error", http.StatusInternalServerError)
				return
			}
		}

		if err := UpdateUser(db, uint(id), updatedUser); err != nil {
			http.Error(w, "User update error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func DeleteUserHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin, err := GetCurrentUser(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if admin.Role != "admin" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		id, err := strconv.ParseUint(r.FormValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}
		if uint(id) == admin.ID {
			http.Error(w, "You cannot delete your own account", http.StatusForbidden)
			return
		}

		if err := db.Model(&Book{}).
			Where("borrower_id = ?", uint(id)).
			Update("borrower_id", nil).Error; err != nil {
			http.Error(w, "Could not update borrowed books", http.StatusInternalServerError)
			return
		}

		if err := DeleteUser(db, uint(id)); err != nil {
			http.Error(w, "User deletion error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}
