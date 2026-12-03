package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/gorm"
)

type AdminPageData struct {
	Books []Book
	Users []User
}

func main() {
	db, err := ConnectDatabase()
	if err != nil {
		log.Println("Database connection error:", err)
		return
	}

	if os.Getenv("SHOW_GO_FEATURES") == "1" {
		ShowGoFeatures()
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Println("Database error:", err)
		return
	}
	defer sqlDB.Close()

	if err := db.AutoMigrate(&User{}, &Book{}); err != nil {
		log.Println("Migration error:", err)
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
		log.Println("Book seeding error:", err)
		return
	}

	log.Println("Database tables are ready")

	startServer(db)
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

		page, err := template.ParseFiles("templates/catalog.html")
		if err != nil {
			log.Println("Catalog template error:", err)
			http.Error(w, "Page loading error", http.StatusInternalServerError)
			return
		}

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
		log.Println("Server started: http://localhost:8080")
		serverErrors <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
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
