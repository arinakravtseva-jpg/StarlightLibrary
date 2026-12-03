package main

import (
	"fmt"

	"gorm.io/gorm"
)

func CreateUser(db *gorm.DB, user *User) error {
	result := db.Create(user)

	if result.Error != nil {
		return result.Error
	}

	fmt.Println("User added to database:", user.Login)
	return nil
}
func GetUser(db *gorm.DB, id uint) (User, error) {
	var user User

	result := db.First(&user, id)

	if result.Error != nil {
		return user, result.Error
	}

	return user, nil
}
func UpdateUser(db *gorm.DB, id uint, updatedUser User) error {
	var user User

	result := db.First(&user, id)

	if result.Error != nil {
		return result.Error
	}

	result = db.Model(&user).Updates(map[string]interface{}{
		"login":    updatedUser.Login,
		"password": updatedUser.Password,
		"role":     updatedUser.Role,
	})

	if result.Error != nil {
		return result.Error
	}

	fmt.Println("User updated:", updatedUser.Login)
	return nil
}
func DeleteUser(db *gorm.DB, id uint) error {
	var user User

	result := db.First(&user, id)

	if result.Error != nil {
		return result.Error
	}

	result = db.Delete(&user)

	if result.Error != nil {
		return result.Error
	}

	fmt.Println("User deleted:", user.Login)
	return nil
}
func GetUserByLogin(db *gorm.DB, login string) (User, error) {
	var user User

	result := db.Where("login = ?", login).First(&user)

	if result.Error != nil {
		return user, result.Error
	}

	return user, nil
}
