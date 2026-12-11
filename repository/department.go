package repository

import (
	"context"
	"go-api/model/entity"
	"go-api/model/query"
)

type departmentRepository struct{}

type DepartmentRepository interface {
	GetAllDepartments() ([]*entity.Department, error)
}

func NewDepartmentRepository() DepartmentRepository {
	return &departmentRepository{}
}

func (r *departmentRepository) GetAllDepartments() ([]*entity.Department, error) {
	ctx := context.Background()
	department := query.Department.WithContext(ctx)

	departments, err := department.Find()
	if err != nil {
		return nil, err
	}

	return departments, nil
}
