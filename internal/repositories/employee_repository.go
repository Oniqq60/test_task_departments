package repositories

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"org-structure-api/internal/models"
)

type EmployeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) Create(ctx context.Context, emp *models.Employee) error {
	return r.db.WithContext(ctx).Create(emp).Error
}

func (r *EmployeeRepository) GetByID(ctx context.Context, id int64) (*models.Employee, error) {
	var emp models.Employee
	result := r.db.WithContext(ctx).First(&emp, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrEmployeeNotFound
		}
		return nil, result.Error
	}
	return &emp, nil
}

func (r *EmployeeRepository) GetByDepartmentID(ctx context.Context, departmentID int64) ([]models.Employee, error) {
	var employees []models.Employee
	err := r.db.WithContext(ctx).Where("department_id = ?", departmentID).Order("created_at ASC").Find(&employees).Error
	return employees, err
}

func (r *EmployeeRepository) Update(ctx context.Context, emp *models.Employee) error {
	return r.db.WithContext(ctx).Save(emp).Error
}

func (r *EmployeeRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&models.Employee{}, id).Error
}

func (r *EmployeeRepository) ReassignToDepartment(ctx context.Context, fromDepartmentID, toDepartmentID int64) error {
	return r.db.WithContext(ctx).Model(&models.Employee{}).
		Where("department_id = ?", fromDepartmentID).
		Update("department_id", toDepartmentID).Error
}

func (r *EmployeeRepository) CountByDepartmentID(ctx context.Context, departmentID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Employee{}).Where("department_id = ?", departmentID).Count(&count).Error
	return count, err
}
