package main

import (
	"fmt"

	"gorm.io/gorm"
)

func CreateBook(db *gorm.DB, book *Book) error {
	result := db.Create(book)

	if result.Error != nil {
		return result.Error
	}

	fmt.Println("Book added to database:", book.Title)
	return nil
}
func GetBook(db *gorm.DB, id uint) (Book, error) {
	var book Book

	result := db.First(&book, id)

	if result.Error != nil {
		return book, result.Error
	}

	return book, nil
}
func UpdateBook(db *gorm.DB, id uint, updatedBook Book) error {
	var book Book

	result := db.First(&book, id)
	if result.Error != nil {
		return result.Error
	}

	result = db.Model(&book).Updates(map[string]interface{}{
		"title":       updatedBook.Title,
		"author":      updatedBook.Author,
		"year":        updatedBook.Year,
		"description": updatedBook.Description,
		"available":   updatedBook.Available,
	})

	if result.Error != nil {
		return result.Error
	}

	fmt.Println("Book updated:", book.Title)
	return nil
}
func DeleteBook(db *gorm.DB, id uint) error {
	var book Book

	result := db.First(&book, id)

	if result.Error != nil {
		return result.Error
	}

	result = db.Delete(&book)

	if result.Error != nil {
		return result.Error
	}

	fmt.Println("Book deleted:", book.Title)
	return nil
}
