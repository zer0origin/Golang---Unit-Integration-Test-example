package main

import (
	"TestingExample/models"
	"fmt"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	models.UserRepository
}

type UserCreateRequest struct {
	Name string
	Id   string
}

func (u UserController) createUser(ctx *gin.Context) {
	userReq := &UserCreateRequest{}
	err := ctx.BindJSON(userReq)
	if err != nil {
		fmt.Printf("error binding json to struct: %v", err.Error())
	}

	u.AddUser(models.User{
		Name: userReq.Name,
		Id:   userReq.Id,
	})

	ctx.JSON(200, gin.H{"username": userReq.Name})
	return
}

type UserDeleteRequest struct {
	Id string
}

func (u UserController) deleteUser(ctx *gin.Context) {
	userReq := &UserDeleteRequest{}
	err := ctx.BindJSON(userReq)
	if err != nil {
		fmt.Printf("error binding json to struct: %v", err.Error())
	}

	u.DeleteUser(models.User{
		Id: userReq.Id,
	})

	ctx.JSON(200, gin.H{"userId": userReq.Id})
	return
}
