package controller

import (
	"go-api/controller/dto"
	"go-api/service"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

func AuthController(router *gin.Engine) {
	routes := router.Group("/auth")
	{
		routes.POST("/login", login)
	}
}



func login(c *gin.Context) {
	userAuthService := service.NewUserAuthenService()

	var loginData struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&loginData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	user, err := userAuthService.Login(loginData.Email, loginData.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}

	userInfo := dto.UserInfo{}

	copier.Copy(&userInfo, &user)

	userInfo.SetFullName(user.FirstName, user.LastName)

	c.JSON(200, userInfo)
}
