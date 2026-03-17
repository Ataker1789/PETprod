package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Ataker1789/PETprod/internal/handlers"
	"github.com/Ataker1789/PETprod/internal/repository"
	"github.com/Ataker1789/PETprod/internal/service"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	// Поддержка DATABASE_URL для обратной совместимости, иначе собираем из отдельных переменных
	databaseURL := os.Getenv("DATABASE_URL")
	var psqlInfo string
	if databaseURL != "" {
		psqlInfo = databaseURL
	} else {
		host := os.Getenv("DB_HOST")
		port := os.Getenv("DB_PORT")
		user := os.Getenv("DB_USER")
		password := os.Getenv("DB_PASSWORD")
		dbname := os.Getenv("DB_NAME")

		if host == "" || port == "" || user == "" || password == "" || dbname == "" {
			log.Fatal("One or more database environment variables are missing (DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME)")
		}

		psqlInfo = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			host, port, user, password, dbname)
	}

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Создаем таблицу, если её нет (простая инициализация, лучше миграциями)
	createTableSQL := `
    CREATE TABLE IF NOT EXISTS tasks (
        id SERIAL PRIMARY KEY,
        title TEXT NOT NULL,
        description TEXT,
        completed BOOLEAN DEFAULT FALSE,
        created_at TIMESTAMP DEFAULT NOW()
    );`
	if _, err := db.Exec(createTableSQL); err != nil {
		log.Fatal(err)
	}

	repo := repository.NewPostgresTaskRepo(db)
	svc := service.NewTaskService(repo)
	h := handlers.NewTaskHandlers(svc)

	r := mux.NewRouter()
	r.HandleFunc("/tasks", h.CreateTask).Methods("POST")
	r.HandleFunc("/tasks", h.GetAllTasks).Methods("GET")
	r.HandleFunc("/tasks/{id:[0-9]+}", h.GetTask).Methods("GET")
	r.HandleFunc("/tasks/{id:[0-9]+}", h.UpdateTask).Methods("PUT")
	r.HandleFunc("/tasks/{id:[0-9]+}", h.DeleteTask).Methods("DELETE")

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}