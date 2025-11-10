package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"task_manager/internal/db"
	"task_manager/internal/handlers"
	jwtmiddleware "task_manager/internal/middleware"
)

func main() {
	// Загружаем .env
	err := godotenv.Load()
	if err != nil {
		log.Println(".env not found, using system environment")
	}

	// Подключение к БД
	database, err := db.Connect()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// Роутер
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// HTML-страницы
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/index.html")
	})
	r.Get("/tasks", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/tasks.html")
	})

	// API маршруты
	r.Route("/api", func(api chi.Router) {
		api.Post("/register", handlers.Register(database))
		api.Post("/login", handlers.Login(database))
		api.Post("/logout", handlers.Logout())

		api.Group(func(pr chi.Router) {
			pr.Use(jwtmiddleware.JWTAuth)
			pr.Get("/tasks", handlers.GetTasks(database))
			pr.Post("/tasks", handlers.CreateTask(database))
			pr.Put("/tasks/{id}", handlers.UpdateTask(database))
			pr.Delete("/tasks/{id}", handlers.DeleteTask(database))
		})
	})

	// Запуск
	addr := ":8080"
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Println("Server running at", addr)
	log.Fatal(srv.ListenAndServe())
}
