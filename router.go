package main

import (
	"TestingExample/models"

	"github.com/gin-gonic/gin"
)

func CreateRouter(userRepository models.UserRepository) *gin.Engine {
	router := gin.Default()
	userController := UserController{userRepository}
	router.Handle("POST", "/User/Create", userController.createUser)
	router.Handle("DELETE", "/User/Delete", userController.deleteUser)

	return router
}
