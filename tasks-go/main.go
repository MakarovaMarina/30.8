package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"tasks-go/storage"

	_ "github.com/lib/pq"
)

func main() {
	connStr := "host=localhost port=5432 user=postgres password=12345 dbname=tasks sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	s := storage.New(db)

	task := &storage.Task{
		Opened:     time.Now().Unix(),
		Closed:     0,
		AuthorID:   1,
		AssignedID: 2,
		Title:      "Проверка Go",
		Content:    "Пример задачи на Go",
	}

	if err := s.CreateTask(task); err != nil {
		log.Fatal("Ошибка создания:", err)
	}
	fmt.Println("Создана задача с ID:", task.ID)

	all, _ := s.GetAllTasks()
	fmt.Println("Всего задач:", len(all))
}
