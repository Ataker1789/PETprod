package integration

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/Ataker1789/PETprod/internal/models"
	"github.com/Ataker1789/PETprod/internal/repository"
	_ "github.com/lib/pq" 

	"github.com/ory/dockertest/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var db *sql.DB

func TestMain(m *testing.M) {
	pool, err := dockertest.NewPool("")
	if err != nil {
		log.Fatalf("Could not connect to docker: %s", err)
	}

	resource, err := pool.Run("postgres", "15-alpine", []string{
		"POSTGRES_USER=test",
		"POSTGRES_PASSWORD=test",
		"POSTGRES_DB=testdb",
	})
	if err != nil {
		log.Fatalf("Could not start resource: %s", err)
	}

	if err = pool.Retry(func() error {
		var err error
		db, err = sql.Open("postgres", fmt.Sprintf("postgres://test:test@localhost:%s/testdb?sslmode=disable", resource.GetPort("5432/tcp")))
		if err != nil {
			return err
		}
		return db.Ping()
	}); err != nil {
		log.Fatalf("Could not connect to docker: %s", err)
	}

	createTableSQL := `
    CREATE TABLE tasks (
        id SERIAL PRIMARY KEY,
        title TEXT NOT NULL,
        description TEXT,
        completed BOOLEAN DEFAULT FALSE,
        created_at TIMESTAMP DEFAULT NOW()
    );`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	code := m.Run()

	if err := pool.Purge(resource); err != nil {
		log.Fatalf("Could not purge resource: %s", err)
	}

	os.Exit(code)
}

func TestPostgresRepo_CreateAndGet(t *testing.T) {
	repo := repository.NewPostgresTaskRepo(db)
	task := &models.Task{
		Title:       "Integration Test",
		Description: "Test Description",
		Completed:   false,
		CreatedAt:   time.Now(),
	}

	err := repo.Create(task)
	require.NoError(t, err)
	assert.NotZero(t, task.ID)

	fetched, err := repo.GetByID(task.ID)
	require.NoError(t, err)
	assert.Equal(t, task.Title, fetched.Title)
	assert.Equal(t, task.Description, fetched.Description)
}
