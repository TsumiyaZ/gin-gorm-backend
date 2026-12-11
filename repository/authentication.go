package repository

import (
	"context"
	"go-api/model/entity"
	"go-api/model/query"
)

type authenticationRepository struct{}

type AuthenticationRepository interface {
	GetAuthenticationByID(userID int32) (*entity.Authentication, error)
}

func NewAuthenticationRepository() AuthenticationRepository {
	return &authenticationRepository{}
}

func (r *authenticationRepository) GetAuthenticationByID(userID int32) (*entity.Authentication, error) {
	ctx := context.Background()
	authenticationQuery := query.Authentication.WithContext(ctx)

	authentication, err := authenticationQuery.Where(query.Authentication.UserID.Eq(userID)).First()
	return authentication, err
}