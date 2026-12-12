package system

import (
	"log"

	"go-api/config"
	"go-api/controller"
	"go-api/repository"
	"go-api/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func StartServer(cfg config.Config, db *gorm.DB) {
	gin.SetMode(cfg.GinMode)

	userRepo := repository.NewUserRepository(db)
	authRepo := repository.NewAuthenticationRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	userService := service.NewUserService(userRepo)
	authService := service.NewUserAuthenService(userRepo, authRepo, sessionRepo)

	userController := controller.NewUserController(userService)
	authController := controller.NewAuthController(authService)

	router := setupRouter(userController, authController, sessionRepo)

	log.Printf("Server is running on port %s", cfg.ServerPort)
	router.Run(":" + cfg.ServerPort)
}
