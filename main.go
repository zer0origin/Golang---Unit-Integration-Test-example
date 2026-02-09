package main

import (
	"TestingExample/models"
	"database/sql"
	"fmt"
	"os"
)

var DbConString = os.Getenv("DB_CONNECTION_STRING") //Set environment variable or change to string.

func main() {
	db, err := sql.Open("postgres", DbConString) //Get the data connection string from DbConString.
	if err != nil {
		return
	}

	err = db.Ping() //Open Connection
	if err != nil {
		return
	}
	defer db.Close()

	userRepository := models.NewUserRepository(db)
	router := CreateRouter(userRepository)
	err = router.Run(":8080")
	if err != nil {
		fmt.Printf("failed to start router: %v", err.Error())
		return
	}
}
