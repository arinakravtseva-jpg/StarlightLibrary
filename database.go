package main

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDatabase() (*gorm.DB, error) {
	password := os.Getenv("DB_PASSWORD")

	dsn := fmt.Sprintf(
		"host=127.0.0.1 user=postgres password=%s dbname=starlight_library port=5432 sslmode=disable",
		password,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, err
	}

	fmt.Println("Database connected successfully")

	return db, nil
}
