package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var sessions = make(map[string]uint)
var sessionsMutex sync.Mutex

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func CheckPassword(password string, hash string) error {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)

	return err
}
func RegisterUser(db *gorm.DB, login string, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	user := User{
		Login:    login,
		Password: hash,
		Role:     "client",
	}

	return CreateUser(db, &user)
}
func RegisterHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			http.ServeFile(w, r, "templates/register.html")
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Form error", http.StatusBadRequest)
			return
		}

		login := strings.TrimSpace(r.FormValue("login"))
		password := r.FormValue("password")

		if login == "" || password == "" {
			http.Error(w, "Login and password are required", http.StatusBadRequest)
			return
		}

		err = RegisterUser(db, login, password)
		if err != nil {
			http.Error(w, "Registration error: "+err.Error(), http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}
func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			http.ServeFile(w, r, "templates/login.html")
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Form error", http.StatusBadRequest)
			return
		}

		login := strings.TrimSpace(r.FormValue("login"))
		password := r.FormValue("password")

		user, err := GetUserByLogin(db, login)
		if err != nil {
			http.Error(w, "User not found", http.StatusUnauthorized)
			return
		}

		if err := CheckPassword(password, user.Password); err != nil {
			http.Error(w, "Incorrect password", http.StatusUnauthorized)
			return
		}

		sessionID, err := createSession(user.ID)
		if err != nil {
			http.Error(w, "Session creation error", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400,
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
func createSession(userID uint) (string, error) {
	sessionBytes := make([]byte, 32)

	_, err := rand.Read(sessionBytes)
	if err != nil {
		return "", err
	}

	sessionID := hex.EncodeToString(sessionBytes)

	sessionsMutex.Lock()
	sessions[sessionID] = userID
	sessionsMutex.Unlock()

	return sessionID, nil
}
func GetCurrentUser(db *gorm.DB, r *http.Request) (User, error) {
	var user User

	cookie, err := r.Cookie("session_id")
	if err != nil {
		return user, err
	}

	sessionsMutex.Lock()
	userID, exists := sessions[cookie.Value]
	sessionsMutex.Unlock()

	if !exists {
		return user, fmt.Errorf("session not found")
	}

	return GetUser(db, userID)
}
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")

	if err == nil {
		sessionsMutex.Lock()
		delete(sessions, cookie.Value)
		sessionsMutex.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
