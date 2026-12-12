package controller

import (
	"go-api/controller/dto"
	"go-api/service"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

type AuthController struct {
	authService service.UserAuthenService
}

func NewAuthController(authService service.UserAuthenService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var loginData struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&loginData); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return	
	}

	user, err := ctrl.authService.Login(c.Request.Context(), loginData.Email, loginData.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}

	userInfo := dto.UserInfo{}
	copier.Copy(&userInfo, user)
	userInfo.SetFullName(user.FirstName, user.LastName)

	c.JSON(200, userInfo)
}
