package controller

import (
	"CRUDGO/model",
	"github.com/gin-gonic/gin"
)

type  userController struct {
	//use case / serviceee no laravel leyer
}


func NewUserController() UserController {
	return userController{}
}

func (u *userController) GetUsers(ctx *gin.Context) {
	users := []model.User{
		{
			Id: 1,
			name: "Casada?",
			age: 16,
			role: "admin"
		}
	}

	ctx.JSON(200, users)
}