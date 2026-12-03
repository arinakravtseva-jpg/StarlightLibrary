package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"gorm.io/gorm"
)

type LibraryItem interface {
	GetInfo()
}

type AdminPageData struct {
	Books []Book
	Users []User
}

func main() {

	db, err := ConnectDatabase()
	if err != nil {
		fmt.Println("Database connection error:", err)
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		fmt.Println("Database error:", err)
		return
	}
	defer sqlDB.Close()
	if err := db.AutoMigrate(&User{}, &Book{}); err != nil {
		fmt.Println("Migration error:", err)
		return
	}

	adminLogin := os.Getenv("ADMIN_LOGIN")
	adminPassword := os.Getenv("ADMIN_PASSWORD")

	if adminLogin != "" && adminPassword != "" {
		if err := CreateAdmin(db, adminLogin, adminPassword); err != nil {
			log.Println("Admin creation:", err)
		} else {
			log.Println("Admin account created successfully")
		}
	}

	if err := SeedBooks(db); err != nil {
		fmt.Println("Book seeding error:", err)
		return
	}

	fmt.Println("Database tables are ready")

	newUser := User{
		Login:    "reader02",
		Password: "hashed_password",
		Role:     "client",
	}

	if err := CreateUser(db, &newUser); err != nil {
		fmt.Println("Create user error:", err)
		return
	}

	fmt.Println("New user ID:", newUser.ID)

	foundUser, err := GetUser(db, newUser.ID)
	if err != nil {
		fmt.Println("Get user error:", err)
		return
	}

	fmt.Println("Found user in database:", foundUser.Login)

	updatedUser := User{
		Login:    "reader02_updated",
		Password: "hashed_password",
		Role:     "admin",
	}

	if err := UpdateUser(db, newUser.ID, updatedUser); err != nil {
		fmt.Println("Update user error:", err)
		return
	}

	if err := DeleteUser(db, newUser.ID); err != nil {
		fmt.Println("Delete user error:", err)
		return
	}

	borrower := User{
		Login:    "reader03",
		Password: "hashed_password",
		Role:     "client",
	}

	if err := CreateUser(db, &borrower); err != nil {
		fmt.Println("Create borrower error:", err)
		return
	}

	borrowerID := borrower.ID

	borrowedBook := Book{
		Title:      "The Stolen Heir",
		Author:     "Holly Black",
		Year:       2023,
		Available:  false,
		BorrowerID: &borrowerID,
	}

	if err := CreateBook(db, &borrowedBook); err != nil {
		fmt.Println("Create borrowed book error:", err)
		return
	}

	var bookFromDatabase Book

	if err := db.Preload("Borrower").First(&bookFromDatabase, borrowedBook.ID).Error; err != nil {
		fmt.Println("Find borrowed book error:", err)
		return
	}

	if bookFromDatabase.Borrower != nil {
		fmt.Println("Book borrowed by:", bookFromDatabase.Borrower.Login)
	}

	if err := DeleteBook(db, borrowedBook.ID); err != nil {
		fmt.Println("Delete borrowed book error:", err)
		return
	}

	if err := DeleteUser(db, borrower.ID); err != nil {
		fmt.Println("Delete borrower error:", err)
		return
	}

	newBook := Book{
		Title:       "The Stolen Heir",
		Author:      "Holly Black",
		Year:        2023,
		Description: "Fantasy novel",
		Available:   true,
	}

	if err := CreateBook(db, &newBook); err != nil {
		fmt.Println("Create book error:", err)
		return
	}

	fmt.Println("New book ID:", newBook.ID)
	foundBook, err := GetBook(db, newBook.ID)
	if err != nil {
		fmt.Println("Get book error:", err)
		return
	}

	fmt.Println("Found book in database:", foundBook.Title)
	updatedBook := Book{
		Title:       "The Stolen Heir",
		Author:      "Holly Black",
		Year:        2023,
		Description: "Updated fantasy novel",
		Available:   false,
	}

	if err := UpdateBook(db, newBook.ID, updatedBook); err != nil {
		fmt.Println("Update book error:", err)
		return
	}
	if err := DeleteBook(db, newBook.ID); err != nil {
		fmt.Println("Delete book error:", err)
		return
	}

	libraryName := "Starlight Library"
	rating := 4.8
	isOpen := true

	books := []string{
		"A Court of Thorns and Roses",
		"A Court of Mist and Fury",
		"A Court of Wings and Ruin",
		"A Court of Frost and Starlight",
		"A Court of Silver Flames",
		"Throne of Glass",
		"Crown of Midnight",
		"The Assassin's Blade",
		"Heir of Fire",
		"Queen of Shadows",
		"Empire of Storms",
		"Tower of Dawn",
		"Kingdom of Ash",
		"House of Earth and Blood",
		"House of Sky and Breath",
		"House of Flame and Shadow",
	}
	bookTitle := "A Court of Thorns and Roses"
	book := Book{
		Title:       "A Court of Thorns and Roses",
		Author:      "Sarah J. Maas",
		Year:        2015,
		Description: "Fantasy novel",
		Available:   true,
	}

	var item LibraryItem = book
	item.GetInfo()

	book.CheckAvailability()
	book.BorrowBook()
	book.CheckAvailability()
	user := User{
		ID:       1,
		Login:    "reader01",
		Password: "hashed_password",
		Role:     "client",
	}

	fmt.Println("Book title:", book.Title)
	fmt.Println("Author:", book.Author)
	fmt.Println("Year:", book.Year)
	fmt.Println("Description:", book.Description)
	fmt.Println("Available:", book.Available)

	fmt.Println("User ID:", user.ID)
	fmt.Println("User login:", user.Login)
	fmt.Println("User role:", user.Role)

	bookavailability := map[string]bool{
		"A Court of Thorns and Roses": true,
		"Throne of Glass":             false,
		"House of Earth and Blood":    true,
	}
	bookavailability["Throne of Glass"] = true
	available, exists := bookavailability["Throne of Glass"]

	if exists {
		fmt.Println("Books exists in map:", available)
	} else {
		fmt.Println("Books not found in map:")
	}
	fmt.Println("Throne of Glass available:", bookavailability["Throne of Glass"])
	action := "add"

	catalogBook, err := findBook(books, "Throne of Glass")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Found:", catalogBook)
	}

	fmt.Println("Library:", libraryName)
	fmt.Println("Rating:", rating)
	fmt.Println("Is open:", isOpen)

	fmt.Println("Book:", bookTitle)
	if book.Available {
		fmt.Println("Status: Available")
	} else {
		fmt.Println("Status: Borrowed")
	}
	switch action {
	case "show":
		showBooks(books)
	case "search":
		searchBooks(books, "Throne of Glass")
	case "add":
		books = addBooks(books, "The Stolen Heir")
		showBooks(books)
	default:
		fmt.Println("Unknown action")
	}
	fmt.Println("Books:", len(books))
	startServer(db)

}
func showBooks(books []string) {
	fmt.Println("Book catalog:")
	for _, book := range books {
		fmt.Println("-", book)
	}
}
func searchBooks(books []string, title string) {
	for _, book := range books {
		if book == title {
			fmt.Println("Book found:", book)
			return
		}
	}
	fmt.Println("Book not found")
}
func findBook(books []string, title string) (string, error) {
	for _, book := range books {
		if book == title {
			return book, nil
		}
	}
	return "", fmt.Errorf("book not found: %s", title)
}
func addBooks(books []string, title string) []string {
	books = append(books, title)
	fmt.Println("Book added:", title)
	return books
}
func (b Book) CheckAvailability() {
	if b.Available {
		fmt.Println("This book is available")
	} else {
		fmt.Println("This book is borrowed")
	}
}
func (b *Book) BorrowBook() {
	b.Available = false
}
func (b Book) GetInfo() {
	fmt.Println("Title:", b.Title)
	fmt.Println("Author:", b.Author)
}

func startServer(db *gorm.DB) {

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		user, err := GetCurrentUser(db, r)

		var login string

		if err == nil {
			login = user.Login
		}

		page, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, "Page loading error", http.StatusInternalServerError)
			log.Println("Template error:", err)
			return
		}

		if err := page.Execute(w, login); err != nil {
			log.Println("Page display error:", err)
		}
	})

	http.HandleFunc("/catalog", func(w http.ResponseWriter, r *http.Request) {

		var books []Book

		result := db.Find(&books)
		if result.Error != nil {
			http.Error(w, "Ошибка загрузки книг", http.StatusInternalServerError)
			return
		}

		page := template.Must(template.ParseFiles("templates/catalog.html"))

		if err := page.Execute(w, books); err != nil {
			log.Println("Catalog page error:", err)
		}
	})

	http.HandleFunc("/api/books", BooksJSONHandler(db))
	http.HandleFunc("/login", LoginHandler(db))

	http.HandleFunc("/register", RegisterHandler(db))
	http.HandleFunc("/logout", LogoutHandler)

	http.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		user, err := GetCurrentUser(db, r)

		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if user.Role != "admin" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}

		var data AdminPageData

		if err := db.Find(&data.Books).Error; err != nil {
			http.Error(w, "Ошибка загрузки книг", http.StatusInternalServerError)
			return
		}

		if err := db.Find(&data.Users).Error; err != nil {
			http.Error(w, "Ошибка загрузки пользователей", http.StatusInternalServerError)
			return
		}

		page, err := template.ParseFiles("templates/admin.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			log.Println("Admin template error:", err)
			return
		}

		if err := page.Execute(w, data); err != nil {
			log.Println("Admin page error:", err)
		}
	})

	http.HandleFunc("/admin/books/add", AddBookHandler(db))
	http.HandleFunc("/admin/books/edit", EditBookHandler(db))
	http.HandleFunc("/admin/books/delete", DeleteBookHandler(db))
	http.HandleFunc("/admin/users/add", AddUserHandler(db))
	http.HandleFunc("/admin/users/edit", EditUserHandler(db))
	http.HandleFunc("/admin/users/delete", DeleteUserHandler(db))

	server := &http.Server{
		Addr: ":8080",
	}

	serverErrors := make(chan error, 1)

	go func() {
		fmt.Println("Server started: http://localhost:8080")
		serverErrors <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	select {
	case sig := <-stop:
		log.Println("Shutdown signal received:", sig)

	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Println("Server error:", err)
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Println("Shutdown error:", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Println("Server close error:", closeErr)
		}
	}

	log.Println("Server stopped successfully")
}
