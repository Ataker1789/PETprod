package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func baseURL() string {
	if url := os.Getenv("API_URL"); url != "" {
		return url
	}
	return "http://localhost:8080"
}

func TestTaskLifecycle(t *testing.T) {
	api := baseURL()

	// Создание задачи
	createReq := map[string]string{
		"title":       "My Task",
		"description": "Test task",
	}
	data, err := json.Marshal(createReq)
	require.NoError(t, err)

	resp, err := http.Post(api+"/tasks", "application/json", bytes.NewReader(data))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var created struct {
		ID          int       `json:"id"`
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Completed   bool      `json:"completed"`
		CreatedAt   time.Time `json:"created_at"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	assert.Equal(t, createReq["title"], created.Title)
	assert.Equal(t, createReq["description"], created.Description)
	assert.False(t, created.Completed)
	assert.NotZero(t, created.ID)

	taskURL := fmt.Sprintf("%s/tasks/%d", api, created.ID)

	// Получение по ID
	resp, err = http.Get(taskURL)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var got map[string]interface{}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
	assert.Equal(t, float64(created.ID), got["id"])

	// Обновление (PUT)
	updateReq := map[string]interface{}{
		"title":       "Updated Task",
		"description": "Updated description",
		"completed":   true,
	}
	data, err = json.Marshal(updateReq)
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPut, taskURL, bytes.NewReader(data))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var updated map[string]interface{}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&updated))
	assert.Equal(t, "Updated Task", updated["title"])
	assert.Equal(t, true, updated["completed"])

	// Удаление
	req, err = http.NewRequest(http.MethodDelete, taskURL, nil)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	// Проверка что задача удалена — должна вернуть 404
	resp, err = http.Get(taskURL)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}
