package main

import (
	"fmt"

	"gorm.io/gorm"
)

func CreateAdmin(db *gorm.DB, login string, password string) error {
	var existingUser User

	result := db.Where("login = ?", login).First(&existingUser)

	if result.Error == nil {
		return fmt.Errorf("user with this login already exists")
	}

	if result.Error != gorm.ErrRecordNotFound {
		return result.Error
	}

	hashedPassword, err := HashPassword(password)
	if err != nil {
		return err
	}

	admin := User{
		Login:    login,
		Password: hashedPassword,
		Role:     "admin",
	}

	return db.Create(&admin).Error
}
