package service

import (
	"go-api/model/entity"
	"go-api/repository"
)

type userService struct{}

type UserService interface {
	GetUserByEmail(email string) (*entity.User, error)
}

func NewUser() UserService {
	return &userService{}
}

func (s *userService) GetUserByEmail(email string) (*entity.User, error) {
	userRepo := repository.NewUserRepository()
	user, err := userRepo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}

	return user, nil
}
