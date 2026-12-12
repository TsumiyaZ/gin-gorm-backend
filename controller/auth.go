package controller

import (
	"go-api/controller/dto"
	"go-api/service"
	"go-api/utils"
	"strconv"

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

	jwt, refresh, refreshExp, err := utils.GenerateTokenPair(strconv.Itoa(userInfo.UserID))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate tokens"})
		return
	}

	userInfo.JwtToken = jwt
	userInfo.RefreshToken = refresh
	userAgent := c.Request.UserAgent()
	ipAddress := c.ClientIP()

	err = ctrl.authService.AddSession(c.Request.Context(), int32(userInfo.UserID), refresh, refreshExp, userAgent, ipAddress)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to add session"})
		return
	}

	c.JSON(200, userInfo)
}

func (ctrl *AuthController) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "refresh_token is required"})
		return
	}

	userInfo, err := ctrl.authService.Refresh(
		c.Request.Context(),
		req.RefreshToken,
		c.Request.UserAgent(),
		c.ClientIP(),
	)
	if err != nil {
		c.JSON(401, gin.H{"error": "Invalid refresh token"})
		return
	}

	c.JSON(200, userInfo)
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "refresh_token is required"})
		return
	}

	if err := ctrl.authService.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		c.JSON(500, gin.H{"error": "Failed to logout"})
		return
	}

	c.JSON(200, gin.H{"message": "logged out"})
}
