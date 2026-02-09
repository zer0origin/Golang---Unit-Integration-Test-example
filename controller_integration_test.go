package main

import (
	"TestingExample/models"
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"github.com/go-playground/assert/v2"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestUserCreateIntegration(t *testing.T) {
	testUser := models.User{
		Name: "Test2",
		Id:   "2",
	}

	ctx := context.Background()
	ctr, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)
	defer ctr.Terminate(ctx)
	connectionString := ctr.MustConnectionString(ctx, "sslmode=disable")

	bytes, err := json.Marshal(testUser)
	require.NoError(t, err)
	request := httptest.NewRequest(
		"POST",
		"/User/Create",
		strings.NewReader(string(bytes)),
	)

	db, err := sql.Open("postgres", connectionString)
	userRepository := models.NewUserRepository(db)
	w := httptest.NewRecorder()
	router := CreateRouter(userRepository)
	router.ServeHTTP(w, request)

	result := db.QueryRow(`select "name", "id" from users where "id" = $1`, testUser.Id)
	var user = models.User{}
	err = result.Scan(&user.Name, &user.Id)
	require.NoError(t, err)

	assert.Equal(t, w.Code, 200)
	assert.Equal(t, user.Name, testUser.Name)
	assert.Equal(t, user.Id, testUser.Id)
}
