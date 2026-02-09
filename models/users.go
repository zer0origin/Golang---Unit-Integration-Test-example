package models

import (
	"database/sql"
	_ "embed"
)

type UserRepository interface {
	AddUser(User) bool
	DeleteUser(User) bool
	FindUser(id string) (User, error)
}

type User struct {
	Name string
	Id   string
}

type userImplementation struct {
	*sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	createTable(db)
	return &userImplementation{
		DB: db,
	}
}

func (u *userImplementation) AddUser(user User) bool {
	_, err := u.Exec(`INSERT INTO users("name", "id") VALUES ($1, $2)`, user.Name, user.Id)
	if err != nil {
		return false
	}

	return true
}

func (u *userImplementation) FindUser(id string) (User, error) {
	result := u.DB.QueryRow(`select "name", "id" from users where "id" = $1`, id)
	var found = User{}
	err := result.Scan(&found.Name, &found.Id)

	return found, err
}

func (u *userImplementation) DeleteUser(user User) bool {
	_, err := u.Exec(`DELETE FROM users WHERE id = $1`, user.Id)
	if err != nil {
		return false
	}

	return true
}

//go:embed init.sql
var initSQL string

func createTable(db *sql.DB) {
	_, err := db.Exec(initSQL)
	if err != nil {
		panic(err)
	}
}
