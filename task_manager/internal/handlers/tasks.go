package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"task_manager/internal/middleware"
	"task_manager/internal/models"

	"github.com/go-chi/chi/v5"
)

func GetTasks(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		rows, err := db.Query("SELECT id, title, description, status, deadline, created_at FROM tasks WHERE user_id=$1 ORDER BY created_at DESC", userID)
		if err != nil {
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var tasks []models.Task
		for rows.Next() {
			var t models.Task
			rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Deadline, &t.CreatedAt)
			t.UserID = userID
			tasks = append(tasks, t)
		}
		json.NewEncoder(w).Encode(tasks)
	}
}

func CreateTask(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		var t models.Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		err := db.QueryRow(
			"INSERT INTO tasks (user_id, title, description, status, deadline) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at",
			userID, t.Title, t.Description, "not_started", t.Deadline,
		).Scan(&t.ID, &t.CreatedAt)
		if err != nil {
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		t.UserID = userID
		json.NewEncoder(w).Encode(t)
	}
}

func UpdateTask(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		id, _ := strconv.Atoi(chi.URLParam(r, "id"))
		var t models.Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		_, err := db.Exec(
			"UPDATE tasks SET title=$1, description=$2, status=$3, deadline=$4 WHERE id=$5 AND user_id=$6",
			t.Title, t.Description, t.Status, t.Deadline, id, userID,
		)
		if err != nil {
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}
}

func DeleteTask(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		id, _ := strconv.Atoi(chi.URLParam(r, "id"))
		_, err := db.Exec("DELETE FROM tasks WHERE id=$1 AND user_id=$2", id, userID)
		if err != nil {
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}
}
