package main

import (
	"fmt"

	"gorm.io/gorm"
)

func SeedBooks(db *gorm.DB) error {
	books := []Book{
		{Title: "A Court of Thorns and Roses", Author: "Sarah J. Maas", Year: 2015, Description: "История о мире фейри и магии", Available: true},
		{Title: "A Court of Mist and Fury", Author: "Sarah J. Maas", Year: 2016, Description: "Продолжение истории о фейри", Available: true},
		{Title: "A Court of Wings and Ruin", Author: "Sarah J. Maas", Year: 2017, Description: "Борьба за будущее волшебного мира", Available: true},
		{Title: "A Court of Frost and Starlight", Author: "Sarah J. Maas", Year: 2018, Description: "Зимняя история героев серии", Available: true},
		{Title: "A Court of Silver Flames", Author: "Sarah J. Maas", Year: 2021, Description: "Новая история из мира фейри", Available: true},
		{Title: "Throne of Glass", Author: "Sarah J. Maas", Year: 2012, Description: "История о приключениях и испытаниях", Available: true},
		{Title: "Crown of Midnight", Author: "Sarah J. Maas", Year: 2013, Description: "Продолжение приключений главной героини", Available: true},
		{Title: "The Assassin's Blade", Author: "Sarah J. Maas", Year: 2014, Description: "Истории из прошлого героини", Available: true},
		{Title: "Heir of Fire", Author: "Sarah J. Maas", Year: 2014, Description: "Путешествие к новым силам", Available: true},
		{Title: "Queen of Shadows", Author: "Sarah J. Maas", Year: 2015, Description: "Возвращение и борьба за королевство", Available: true},
		{Title: "Empire of Storms", Author: "Sarah J. Maas", Year: 2016, Description: "Судьба королевств и их жителей", Available: true},
		{Title: "Tower of Dawn", Author: "Sarah J. Maas", Year: 2017, Description: "Путешествие в далёкую страну", Available: true},
		{Title: "Kingdom of Ash", Author: "Sarah J. Maas", Year: 2018, Description: "Завершение большой фэнтези-саги", Available: true},
		{Title: "House of Earth and Blood", Author: "Sarah J. Maas", Year: 2020, Description: "Мир магии, тайн и необычных существ", Available: true},
		{Title: "House of Sky and Breath", Author: "Sarah J. Maas", Year: 2022, Description: "Продолжение истории о магическом мире", Available: true},
		{Title: "House of Flame and Shadow", Author: "Sarah J. Maas", Year: 2024, Description: "Продолжение приключений героев", Available: true},
		{Title: "The Cruel Prince", Author: "Holly Black", Year: 2018, Description: "История о королевстве фейри", Available: true},
		{Title: "The Wicked King", Author: "Holly Black", Year: 2019, Description: "Продолжение истории о мире фейри", Available: true},
		{Title: "The Queen of Nothing", Author: "Holly Black", Year: 2019, Description: "Завершение трилогии о фейри", Available: true},
		{Title: "The Stolen Heir", Author: "Holly Black", Year: 2023, Description: "История о наследнике волшебного мира", Available: true},
	}

	for _, book := range books {
		result := db.Where("title = ?", book.Title).FirstOrCreate(&book)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected > 0 {
			fmt.Println("Book added:", book.Title)
		}
	}

	return nil
}
