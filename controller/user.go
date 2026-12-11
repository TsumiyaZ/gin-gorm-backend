package controller

import (
	"go-api/controller/dto"
	"go-api/service"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

func UserController(router *gin.Engine) {
	routes := router.Group("/users")
	{
		routes.GET("/email/:email", GetUserByEmail)
	}
}

func GetUserByEmail(c *gin.Context) {
	userService := service.NewUser()
	email := c.Param("email")

	user, err := userService.GetUserByEmail(email)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	userInfo := dto.UserInfo{}
	copier.Copy(&userInfo, &user)
	userInfo.SetFullName(user.FirstName, user.LastName)

	c.JSON(200, userInfo)
}
