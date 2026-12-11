package service

import (
	"context"
	"go-api/model/entity"
	"go-api/repository"
)

type userService struct {
	userRepo repository.UserRepository
}

type UserService interface {
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return user, nil
}
