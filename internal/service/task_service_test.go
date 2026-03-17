package service

import (
	"testing"

	"github.com/Ataker1789/PETprod/internal/models"
	"github.com/Ataker1789/PETprod/internal/repository"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestCreateTask_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockTaskRepository(ctrl)
	svc := NewTaskService(mockRepo)

	// Ожидаем вызов Create с любым аргументом, симулируем присвоение ID
	mockRepo.EXPECT().Create(gomock.Any()).DoAndReturn(func(task *models.Task) error {
		task.ID = 1
		return nil
	}).Times(1)

	// Вызов тестируемого метода
	task, err := svc.CreateTask("Test Task", "Description")

	// Проверки
	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, 1, task.ID)
	assert.Equal(t, "Test Task", task.Title)
	assert.Equal(t, "Description", task.Description)
	assert.False(t, task.Completed)
	assert.NotZero(t, task.CreatedAt)
}

func TestCreateTask_EmptyTitle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockTaskRepository(ctrl)
	svc := NewTaskService(mockRepo)

	// Никаких вызовов репозитория не ожидается
	mockRepo.EXPECT().Create(gomock.Any()).Times(0)

	task, err := svc.CreateTask("", "Desc")
	assert.Error(t, err)
	assert.Nil(t, task)
	assert.Equal(t, "title cannot be empty", err.Error())
}
