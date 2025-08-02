package storage

import (
	"database/sql"
)

type Storage struct {
	DB *sql.DB
}

func New(db *sql.DB) *Storage {
	return &Storage{DB: db}
}

func (s *Storage) CreateTask(t *Task) error {
	query := `INSERT INTO tasks (opened, closed, author_id, assigned_id, title, content)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	return s.DB.QueryRow(query, t.Opened, t.Closed, t.AuthorID, t.AssignedID, t.Title, t.Content).Scan(&t.ID)
}

func (s *Storage) GetAllTasks() ([]Task, error) {
	rows, err := s.DB.Query("SELECT id, opened, closed, author_id, assigned_id, title, content FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Opened, &t.Closed, &t.AuthorID, &t.AssignedID, &t.Title, &t.Content); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (s *Storage) GetTasksByAuthor(authorID int) ([]Task, error) {
	rows, err := s.DB.Query("SELECT id, opened, closed, author_id, assigned_id, title, content FROM tasks WHERE author_id = $1", authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Opened, &t.Closed, &t.AuthorID, &t.AssignedID, &t.Title, &t.Content); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (s *Storage) GetTasksByLabel(labelID int) ([]Task, error) {
	query := `
	SELECT t.id, t.opened, t.closed, t.author_id, t.assigned_id, t.title, t.content
	FROM tasks t
	JOIN task_labels tl ON t.id = tl.task_id
	WHERE tl.label_id = $1`
	rows, err := s.DB.Query(query, labelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Opened, &t.Closed, &t.AuthorID, &t.AssignedID, &t.Title, &t.Content); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (s *Storage) UpdateTask(t Task) error {
	query := `UPDATE tasks SET opened = $1, closed = $2, author_id = $3, assigned_id = $4, title = $5, content = $6 WHERE id = $7`
	_, err := s.DB.Exec(query, t.Opened, t.Closed, t.AuthorID, t.AssignedID, t.Title, t.Content, t.ID)
	return err
}

func (s *Storage) DeleteTask(id int) error {
	_, err := s.DB.Exec("DELETE FROM tasks WHERE id = $1", id)
	return err
}

func (s *Storage) CreateManyTasks(tasks []Task) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare("INSERT INTO tasks (opened, closed, author_id, assigned_id, title, content) VALUES ($1, $2, $3, $4, $5, $6)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, t := range tasks {
		if _, err := stmt.Exec(t.Opened, t.Closed, t.AuthorID, t.AssignedID, t.Title, t.Content); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}
