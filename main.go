package main

import "fmt"

type Book struct {
	Title       string
	Author      string
	Year        int
	Description string
	Available   bool
}

type User struct {
	ID       int
	Login    string
	Password string
	Role     string
}

type LibraryItem interface {
	GetInfo()
}

func main() {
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

	foundBook, err := findBook(books, "Throne of Glass")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Found:", foundBook)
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
