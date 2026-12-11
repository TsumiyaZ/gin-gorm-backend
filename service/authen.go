package service

import (
	"fmt"
	"go-api/model/entity"
	"go-api/repository"
	"go-api/utils"
)

type userAuthenService struct{}

type UserAuthenService interface {
	Login(email string, password string) (*entity.User, error)
} 

func NewUserAuthenService() UserAuthenService {
	return &userAuthenService{}
}

func (s *userAuthenService) Login(email string, password string) (*entity.User, error) {
	userRepo := repository.NewUserRepository()
	authRepo := repository.NewAuthenticationRepository()

	user, err := userRepo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}

	auth, err := authRepo.GetAuthenticationByID(user.UserID)
	if err != nil {
		return nil, err
	}

	// 3. ตรวจสอบความถูกต้องของรหัสผ่าน
	if !utils.CheckPasswordHash(password, auth.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	return user, nil
}