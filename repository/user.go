package repository

import (
	"context"
	"go-api/model/entity"
	"go-api/model/query"
)

type userRepository struct{}

type UserRepository interface {
	GetUserByEmail(email string) (*entity.User, error)
}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (u *userRepository) GetUserByEmail(email string) (*entity.User, error) {
	ctx := context.Background()
	userQuery := query.User.WithContext(ctx)

	user, err := userQuery.Where(query.User.Email.Eq(email)).First()
	if err != nil {
		return nil, err
	}

	return user, nil
}
