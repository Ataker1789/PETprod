package service

import (
	"errors"
	"time"

	"github.com/Ataker1789/PETprod/internal/models"
	"github.com/Ataker1789/PETprod/internal/repository"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(title, description string) (*models.Task, error) {
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}
	task := &models.Task{
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
	}
	err := s.repo.Create(task)
	return task, err
}

func (s *TaskService) GetTask(id int) (*models.Task, error) {
	return s.repo.GetByID(id)
}

func (s *TaskService) GetAllTasks() ([]models.Task, error) {
	return s.repo.GetAll()
}

func (s *TaskService) UpdateTask(id int, title, description string, completed bool) (*models.Task, error) {
	task, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	task.Title = title
	task.Description = description
	task.Completed = completed
	err = s.repo.Update(task)
	return task, err
}

func (s *TaskService) DeleteTask(id int) error {
	return s.repo.Delete(id)
}