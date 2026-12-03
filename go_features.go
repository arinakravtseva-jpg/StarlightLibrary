package main

import (
	"fmt"
	"strings"
)

// Interface
type LibraryItem interface {
	GetInfo()
}

// Type alias
type BookTitle = string

// Generic function
func PrintItems[T any](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// Functions for working with a book slice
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

// Methods of the Book structure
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

// Demonstration of Go language features
func ShowGoFeatures() {
	libraryName := "Starlight Library"
	rating := 4.8
	isOpen := true

	books := []BookTitle{
		"A Court of Thorns and Roses",
		"Throne of Glass",
		"House of Earth and Blood",
	}

	bookCount := len(books)

	fmt.Println("Library:", libraryName)
	fmt.Println("Book count:", bookCount)
	fmt.Println("Rating:", rating)
	fmt.Println("Is open:", isOpen)

	// Map
	bookAvailability := map[string]bool{
		"A Court of Thorns and Roses": true,
		"Throne of Glass":             false,
	}

	bookAvailability["Throne of Glass"] = true

	// Conditional
	if isOpen {
		fmt.Println("Library is open")
	} else {
		fmt.Println("Library is closed")
	}

	// Switch
	action := "show"

	switch action {
	case "show":
		fmt.Println("Book catalog:")
		PrintItems(books)
	case "search":
		fmt.Println("Search selected")
	default:
		fmt.Println("Unknown action")
	}

	// Loop
	for title, available := range bookAvailability {
		fmt.Println(title, "available:", available)
	}

	// String package

	fmt.Println("Library name in uppercase:", strings.ToUpper(libraryName))
	var item LibraryItem = Book{
		Title:  "A Court of Thorns and Roses",
		Author: "Sarah J. Maas",
	}
	item.GetInfo()

	book := Book{
		Title:     "Throne of Glass",
		Available: true,
	}

	book.BorrowBook()
	book.CheckAvailability()
	foundBook, err := findBook(books, "Throne of Glass")
	if err != nil {
		fmt.Println("Search error:", err)
	} else {
		fmt.Println("Found book:", foundBook)
	}

	_, err = findBook(books, "Unknown Book")
	if err != nil {
		fmt.Println("Search error:", err)
	}
}
