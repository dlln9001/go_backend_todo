package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func main() {
	var err error
	db, err = sql.Open("pgx", "postgres://postgres:mypassword@localhost:5432/go_todo_db")
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	createTable := `
	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,       
		completed BOOLEAN NOT NULL DEFAULT FALSE 
	);`

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", handler)
	http.HandleFunc("/tasks/", taskHandler)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil) // nil means default ServeMux
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World!")
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Print(r.Method)
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
    w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Handle preflight
    if r.Method == "OPTIONS" {
        w.WriteHeader(http.StatusOK)
	}
        

	if r.Method == "GET" {

		rows, err := db.Query("SELECT * FROM tasks")

		if err != nil {
			log.Fatal(err)
		}

		defer rows.Close()

		tasks := []Task{}

		for rows.Next() {
			var t Task
			err := rows.Scan(&t.ID, &t.Title, &t.Completed)

			if err != nil {
				log.Fatal(err)
			}

			tasks = append(tasks, t)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)

	} else if r.Method == "POST" {

		fmt.Print(r.Body)
		var newTask Task

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&newTask)

		if err != nil {
			log.Fatal(err)
		}

		defer r.Body.Close()

		var id int

		query_err := db.QueryRow(
			`INSERT INTO tasks (title, completed) VALUES ($1, $2) RETURNING id`,
			newTask.Title, newTask.Completed,
		).Scan(&id)

		if query_err != nil {
			log.Fatal(err)
		}

		created_task := Task{
			ID:        id,
			Title:     newTask.Title,
			Completed: newTask.Completed,
		}

		w.Header().Set("Content-Type", "json/application")

		encoder := json.NewEncoder(w)
		encoder.Encode(created_task)

	} else if r.Method == "DELETE" {
		parts := strings.Split(r.URL.Path, "/")
		fmt.Print(parts, r.URL.Path)
		id, err := strconv.Atoi(parts[len(parts)-1])

		if err != nil {
			log.Fatal(err)
		}

		result, err := db.Exec("DELETE FROM tasks WHERE id = $1", id)

		if err != nil {
			log.Fatal(err)
		}

		rows_affected, err := result.RowsAffected()

		if err != nil {
			log.Fatal(err)
		}

		if rows_affected == 0 {
			http.NotFound(w, r)
			return
		}

		fmt.Fprintf(w, "deleted successfully")

	} else if r.Method == "PUT" {
		parts := strings.Split(r.URL.Path, "/")

		id, err := strconv.Atoi(parts[len(parts)-1])

		if err != nil {
			log.Fatal(err)
		}

		var task Task

		err = json.NewDecoder(r.Body).Decode(&task)

		if err != nil {
			log.Fatal(err)
		}

		result, err := db.Exec(
			"UPDATE tasks SET title = $1, completed = $2 WHERE id = $3",
			task.Title, task.Completed, id,
		)

		if err != nil {
			log.Fatal(err)
		}

		rows_affected, err := result.RowsAffected()

		if err != nil {
			log.Fatal(err)
		}

		if rows_affected == 0 {
			http.NotFound(w, r)
			return
		}

		fmt.Fprint(w, "Task updated successfully")
	}
}
