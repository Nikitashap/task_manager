package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"

	"task_manager/internal/util"

	"golang.org/x/crypto/bcrypt"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Register
func Register(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var creds credentials
		if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
			http.Error(w, "invalid input", http.StatusBadRequest)
			return
		}

		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username=$1)", creds.Username).Scan(&exists)
		if err != nil || exists {
			http.Error(w, "user already exists", http.StatusConflict)
			return
		}

		hash, _ := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
		_, err = db.Exec("INSERT INTO users (username, password) VALUES ($1, $2)", creds.Username, string(hash))
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}
}

// Login
func Login(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var creds credentials
		if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
			http.Error(w, "invalid input", http.StatusBadRequest)
			return
		}

		var id int64
		var hash string
		err := db.QueryRow("SELECT id, password FROM users WHERE username=$1", creds.Username).Scan(&id, &hash)
		if err == sql.ErrNoRows || bcrypt.CompareHashAndPassword([]byte(hash), []byte(creds.Password)) != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		hours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOURS"))
		token, err := util.GenerateToken(id, creds.Username, hours)
		if err != nil {
			http.Error(w, "token error", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "auth_token",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   hours * 3600,
			SameSite: http.SameSiteLaxMode,
		})

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}
}

// Logout
func Logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:   "auth_token",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})
		w.Write([]byte(`{"ok":true}`))
	}
}
