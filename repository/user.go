package repository

import (
    "context"

    "go-api/model/entity"
    "go-api/model/query"

    "gorm.io/gorm"
)

type userRepository struct {
    q *query.Query
}


type UserRepository interface {
    GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{
        q: query.Use(db),
    }
}

func (r *userRepository) GetUserByEmail(
    ctx context.Context,
    email string,
) (*entity.User, error) {
    u := r.q.User

    user, err := u.WithContext(ctx).Where(u.Email.Eq(email)).First()
    if err != nil {
        return nil, err
    }

    return user, nil
}