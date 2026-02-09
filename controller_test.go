package main

import (
	"TestingExample/models"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/assert/v2"
	"github.com/stretchr/testify/require"
)

type mockUserRepository struct {
	data map[string]models.User
}

func (m *mockUserRepository) FindUser(id string) (models.User, error) {
	if data, present := m.data[id]; present {
		return data, nil
	}

	return models.User{}, errors.New("user not found")
}

func (m *mockUserRepository) AddUser(user models.User) bool {
	m.data[user.Id] = models.User{
		Name: user.Name,
		Id:   user.Id,
	}

	return true
}

func (m *mockUserRepository) DeleteUser(user models.User) bool {
	delete(m.data, user.Id)
	return true
}

func TestControllerUserCreate(t *testing.T) {
	mock := mockUserRepository{data: make(map[string]models.User, 1)}

	w := httptest.NewRecorder()
	router := CreateRouter(&mock)

	bytes, err := json.Marshal(models.User{Name: "TestUserOne", Id: "1"})
	require.NoError(t, err)

	router.ServeHTTP(w, httptest.NewRequest(
		"POST",
		"/User/Create",
		strings.NewReader(string(bytes)),
	))

	assert.Equal(t, w.Code, 200)
}
