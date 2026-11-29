package main

type Book struct {
	ID          uint `gorm:"primaryKey"`
	Title       string
	Author      string
	Year        int
	Description string
	Available   bool
	BorrowerID  *uint
	Borrower    *User `gorm:"foreignKey:BorrowerID"`
}
type User struct {
	ID       uint   `gorm:"primaryKey"`
	Login    string `gorm:"unique"`
	Password string
	Role     string
}
