//go:generate mockgen -destination=mock_repository.go -package=repository github.com/Ataker1789/PETprod/internal/repository TaskRepository

package repository

import (
    "database/sql"
    "github.com/Ataker1789/PETprod/internal/models"
)

type TaskRepository interface {
    Create(task *models.Task) error
    GetByID(id int) (*models.Task, error)
    GetAll() ([]models.Task, error)
    Update(task *models.Task) error
    Delete(id int) error
}

type PostgresTaskRepo struct {
    db *sql.DB
}

func NewPostgresTaskRepo(db *sql.DB) *PostgresTaskRepo {
    return &PostgresTaskRepo{db: db}
}

func (r *PostgresTaskRepo) Create(task *models.Task) error {
    query := `INSERT INTO tasks (title, description, completed, created_at) 
              VALUES ($1, $2, $3, $4) RETURNING id`
    err := r.db.QueryRow(query, task.Title, task.Description, task.Completed, task.CreatedAt).Scan(&task.ID)
    return err
}

func (r *PostgresTaskRepo) GetByID(id int) (*models.Task, error) {
    task := &models.Task{}
    query := `SELECT id, title, description, completed, created_at FROM tasks WHERE id=$1`
    err := r.db.QueryRow(query, id).Scan(&task.ID, &task.Title, &task.Description, &task.Completed, &task.CreatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    return task, err
}

func (r *PostgresTaskRepo) GetAll() ([]models.Task, error) {
    rows, err := r.db.Query(`SELECT id, title, description, completed, created_at FROM tasks`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var tasks []models.Task
    for rows.Next() {
        var t models.Task
        err = rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)
        if err != nil {
            return nil, err
        }
        tasks = append(tasks, t)
    }
    return tasks, nil
}

func (r *PostgresTaskRepo) Update(task *models.Task) error {
    query := `UPDATE tasks SET title=$1, description=$2, completed=$3 WHERE id=$4`
    _, err := r.db.Exec(query, task.Title, task.Description, task.Completed, task.ID)
    return err
}

func (r *PostgresTaskRepo) Delete(id int) error {
    _, err := r.db.Exec(`DELETE FROM tasks WHERE id=$1`, id)
    return err
}