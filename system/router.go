package system

import (
	"go-api/controller"

	"github.com/gin-gonic/gin"
)

func setupRouter(
	userController *controller.UserController,
	authController *controller.AuthController,
) *gin.Engine {
	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.GET("/ping", ping)

	auth := router.Group("/auth")
	{
		auth.POST("/login", authController.Login)
	}

	users := router.Group("/users")
	{
		users.GET("/email/:email", userController.GetUserByEmail)
	}

	return router
}

func ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
