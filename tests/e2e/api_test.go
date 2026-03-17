package e2e

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

const apiURL = "http://localhost:8080"

func TestTaskLifecycle(t *testing.T) {
    // Создание
    createReq := map[string]string{
        "title":       "My Task",
        "description": "Test task",
    }
    data, _ := json.Marshal(createReq)
    resp, err := http.Post(apiURL+"/tasks", "application/json", bytes.NewReader(data))
    require.NoError(t, err)
    require.Equal(t, http.StatusCreated, resp.StatusCode)

    var created struct {
        ID          int       `json:"id"`
        Title       string    `json:"title"`
        Description string    `json:"description"`
        Completed   bool      `json:"completed"`
        CreatedAt   time.Time `json:"created_at"`
    }
    err = json.NewDecoder(resp.Body).Decode(&created)
    resp.Body.Close()
    require.NoError(t, err)
    assert.Equal(t, createReq["title"], created.Title)
    assert.Equal(t, createReq["description"], created.Description)
    assert.False(t, created.Completed)

    // Получение по ID
    getURL := fmt.Sprintf("%s/tasks/%d", apiURL, created.ID)
    resp, err = http.Get(getURL)
    require.NoError(t, err)
    require.Equal(t, http.StatusOK, resp.StatusCode)
    var got map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&got)
    resp.Body.Close()
    assert.Equal(t, float64(created.ID), got["id"])

    // Обновление (PUT)
    updateReq := map[string]interface{}{
        "title":       "Updated Task",
        "description": "Updated description",
        "completed":   true,
    }
    data, _ = json.Marshal(updateReq)
    req, _ := http.NewRequest(http.MethodPut, getURL, bytes.NewReader(data))
    req.Header.Set("Content-Type", "application/json")
    resp, err = http.DefaultClient.Do(req)
    require.NoError(t, err)
    require.Equal(t, http.StatusOK, resp.StatusCode)
    var updated map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&updated)
    resp.Body.Close()
    assert.Equal(t, "Updated Task", updated["title"])
    assert.Equal(t, true, updated["completed"])

    // Удаление
    req, _ = http.NewRequest(http.MethodDelete, getURL, nil)
    resp, err = http.DefaultClient.Do(req)
    require.NoError(t, err)
    assert.Equal(t, http.StatusNoContent, resp.StatusCode)

    // Проверка, что удалено
    resp, err = http.Get(getURL)
    require.NoError(t, err)
    assert.Equal(t, http.StatusNotFound, resp.StatusCode)
    resp.Body.Close()
}