package system

import (
	"go-api/controller"
	"go-api/repository"
	"go-api/utils"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func setupRouter(
	userController *controller.UserController,
	authController *controller.AuthController,
	sessionRepo repository.SessionRepository,
) *gin.Engine {
	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	publicPaths := []string{
		"/auth/login",
		"/auth/refresh",
		"/auth/logout",
	}

	router.Use(utils.AuthMiddleware(publicPaths, sessionRepo.IsActive))

	router.GET("/ping", ping)

	auth := router.Group("/auth")
	{
		auth.POST("/login", authController.Login)
		auth.POST("/refresh", authController.Refresh)
		auth.POST("/logout", authController.Logout)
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
