package services

import (
	"context"
	"errors"
	"strings"

	"org-structure-api/internal/models"
	"org-structure-api/internal/repositories"
)

var (
	ErrEmptyFullName = errors.New("full_name cannot be empty")
	EmptyPosition    = errors.New("position cannot be empty")
	FullNameTooLong  = errors.New("full_name is too long (max 200 characters)")
	PositionTooLong  = errors.New("position is too long (max 200 characters)")
)

type EmployeeService struct {
	empRepo  *repositories.EmployeeRepository
	deptRepo *repositories.DepartmentRepository
}

func NewEmployeeService(empRepo *repositories.EmployeeRepository, deptRepo *repositories.DepartmentRepository) *EmployeeService {
	return &EmployeeService{
		empRepo:  empRepo,
		deptRepo: deptRepo,
	}
}

func (s *EmployeeService) CreateEmployee(ctx context.Context, departmentID int64, req *models.CreateEmployeeRequest) (*models.Employee, error) {
	_, err := s.deptRepo.GetByID(ctx, departmentID)
	if err != nil {
		return nil, err
	}

	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		return nil, ErrEmptyFullName
	}
	if len(fullName) > 200 {
		return nil, FullNameTooLong
	}

	position := strings.TrimSpace(req.Position)
	if position == "" {
		return nil, EmptyPosition
	}
	if len(position) > 200 {
		return nil, PositionTooLong
	}

	emp := &models.Employee{
		DepartmentID: departmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      req.HiredAt,
	}

	if err := s.empRepo.Create(ctx, emp); err != nil {
		return nil, err
	}

	return emp, nil
}
