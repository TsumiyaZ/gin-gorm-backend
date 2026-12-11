package service

import (
	"context"
	"fmt"
	"go-api/model/entity"
	"go-api/repository"
	"go-api/utils"
)

type userAuthenService struct {
	authRepo repository.AuthenticationRepository
	userRepo repository.UserRepository
}

type UserAuthenService interface {
	Login(ctx context.Context, email string, password string) (*entity.User, error)
}

func NewUserAuthenService(userRepo repository.UserRepository, authRepo repository.AuthenticationRepository) UserAuthenService {
	return &userAuthenService{
		userRepo: userRepo,
		authRepo: authRepo,
	}
}

func (s *userAuthenService) Login(ctx context.Context, email string, password string) (*entity.User, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	auth, err := s.authRepo.GetAuthenticationByID(ctx, user.UserID)
	if err != nil {
		return nil, err
	}

	if !utils.CheckPasswordHash(password, auth.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	return user, nil
}
