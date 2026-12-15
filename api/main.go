package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	password, err := os.ReadFile("/run/secrets/todo_app_password")
	if err != nil {
		log.Fatal("Unable to read database password")
	}

	config, err := pgxpool.ParseConfig("sslmode=disable")
	if err != nil {
		log.Fatal("Invalid database configuration")
	}

	config.ConnConfig.Host = os.Getenv("DB_HOST")
	config.ConnConfig.Database = os.Getenv("DB_NAME")
	config.ConnConfig.User = os.Getenv("DB_USER")
	config.ConnConfig.Password = strings.TrimSpace(string(password))
	config.MaxConns = 5

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatal("Unable to create database pool")
	}
	defer db.Close()

	mux := http.NewServeMux()

	// Liveness
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Readiness
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ready"}`))
	})

	// List tasks
	mux.HandleFunc("GET /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(r.Context(),
			"SELECT id, title, completed, created_at FROM tasks ORDER BY id")
		if err != nil {
			http.Error(w, "Database error", 500)
			return
		}
		defer rows.Close()

		tasks := []Task{}

		for rows.Next() {
			var task Task

			if err := rows.Scan(
				&task.ID,
				&task.Title,
				&task.Completed,
				&task.CreatedAt,
			); err != nil {
				http.Error(w, "Database error", 500)
				return
			}

			tasks = append(tasks, task)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "Database error", 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)
	})

	// Create task
	mux.HandleFunc("POST /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		var task Task

		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "Invalid request", 400)
			return
		}

		task.Title = strings.TrimSpace(task.Title)

		if task.Title == "" || len([]rune(task.Title)) > 255 {
			http.Error(w, "Invalid title", 400)
			return
		}

		err := db.QueryRow(r.Context(),
			`INSERT INTO tasks (title)
             VALUES ($1)
             RETURNING id, title, completed, created_at`,
			task.Title,
		).Scan(&task.ID, &task.Title, &task.Completed, &task.CreatedAt)

		if err != nil {
			http.Error(w, "Database error", 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
	})

	// Update task status
	mux.HandleFunc("PATCH /api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Completed *bool `json:"completed"`
		}

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Completed == nil {
			http.Error(w, "Invalid request", 400)
			return
		}

		result, err := db.Exec(r.Context(),
			"UPDATE tasks SET completed = $1 WHERE id = $2",
			*input.Completed,
			r.PathValue("id"),
		)

		if err != nil {
			http.Error(w, "Database error", 500)
			return
		}

		if result.RowsAffected() == 0 {
			http.Error(w, "Task not found", 404)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	// Delete task
	mux.HandleFunc("DELETE /api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		result, err := db.Exec(r.Context(),
			"DELETE FROM tasks WHERE id = $1",
			r.PathValue("id"),
		)

		if err != nil {
			http.Error(w, "Database error", 500)
			return
		}

		if result.RowsAffected() == 0 {
			http.Error(w, "Task not found", 404)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("API listening on port 8080")
	log.Fatal(server.ListenAndServe())
}
