package repository

import (
	"context"
	"go-api/model/entity"
	"go-api/model/query"

	"gorm.io/gorm"
)

type departmentRepository struct {
	q *query.Query
}

type DepartmentRepository interface {
	GetAllDepartments(ctx context.Context) ([]*entity.Department, error)
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{
		q: query.Use(db),
	}
}

func (r *departmentRepository) GetAllDepartments(ctx context.Context) ([]*entity.Department, error) {
	departments, err := r.q.Department.WithContext(ctx).Find()
	if err != nil {
		return nil, err
	}

	return departments, nil
}
