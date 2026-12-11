package repository

import (
	"context"
	"go-api/model/entity"
	"go-api/model/query"

	"gorm.io/gorm"
)

type authenticationRepository struct {
	q *query.Query
}

type AuthenticationRepository interface {
	GetAuthenticationByID(ctx context.Context, userID int32) (*entity.Authentication, error)
}

func NewAuthenticationRepository(db *gorm.DB) AuthenticationRepository {
	return &authenticationRepository{
		q: query.Use(db),
	}
}

func (r *authenticationRepository) GetAuthenticationByID(ctx context.Context, userID int32) (*entity.Authentication, error) {
	authentication, err := r.q.Authentication.WithContext(ctx).Where(r.q.Authentication.UserID.Eq(userID)).First()
	if err != nil {
		return nil, err
	}
	return authentication, err
}
