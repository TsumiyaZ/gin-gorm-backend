package controller

import (
	"go-api/controller/dto"
	"go-api/service"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(userService service.UserService) *UserController {
	return &UserController{
		userService: userService,
	}
}

func (ctrl *UserController) GetUserByEmail(c *gin.Context) {
	email := c.Param("email")

	user, err := ctrl.userService.GetUserByEmail(
		c.Request.Context(),
		email,
	)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	userInfo := dto.UserInfo{}
	copier.Copy(&userInfo, user)
	userInfo.SetFullName(user.FirstName, user.LastName)

	c.JSON(200, userInfo)
}
