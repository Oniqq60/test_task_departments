package repositories

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"org-structure-api/internal/models"
)

var (
	ErrDepartmentNotFound = errors.New("department not found")
	ErrEmployeeNotFound   = errors.New("employee not found")
)

type DepartmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *DepartmentRepository) Create(ctx context.Context, dept *models.Department) error {
	return r.db.WithContext(ctx).Create(dept).Error
}

func (r *DepartmentRepository) GetByID(ctx context.Context, id int64) (*models.Department, error) {
	var dept models.Department
	result := r.db.WithContext(ctx).First(&dept, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrDepartmentNotFound
		}
		return nil, result.Error
	}
	return &dept, nil
}

func (r *DepartmentRepository) Update(ctx context.Context, dept *models.Department) error {
	return r.db.WithContext(ctx).Save(dept).Error
}

func (r *DepartmentRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&models.Department{}, id).Error
}

func (r *DepartmentRepository) GetChildren(ctx context.Context, parentID int64, depth int) ([]models.Department, error) {
	if depth <= 0 {
		return []models.Department{}, nil
	}

	var children []models.Department
	query := r.db.WithContext(ctx).Where("parent_id = ?", parentID)

	if err := query.Find(&children).Error; err != nil {
		return nil, err
	}

	if depth > 1 {
		for i := range children {
			subChildren, err := r.GetChildren(ctx, children[i].ID, depth-1)
			if err != nil {
				return nil, err
			}
			children[i].Children = subChildren
		}
	}

	return children, nil
}

func (r *DepartmentRepository) GetByParentID(ctx context.Context, parentID *int64) ([]models.Department, error) {
	var depts []models.Department
	query := r.db.WithContext(ctx)
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", parentID)
	}
	err := query.Find(&depts).Error
	return depts, err
}

func (r *DepartmentRepository) ExistsWithSameNameUnderParent(ctx context.Context, name string, parentID *int64, excludeID int64) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.Department{}).Where("name = ?", name)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", parentID)
	}

	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}

	err := query.Count(&count).Error
	return count > 0, err
}

func (r *DepartmentRepository) HasChildren(ctx context.Context, id int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Department{}).Where("parent_id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *DepartmentRepository) GetAllDescendants(ctx context.Context, id int64) ([]int64, error) {
	var ids []int64

	var children []models.Department
	if err := r.db.WithContext(ctx).Where("parent_id = ?", id).Find(&children).Error; err != nil {
		return nil, err
	}

	for _, child := range children {
		ids = append(ids, child.ID)
		descendants, err := r.GetAllDescendants(ctx, child.ID)
		if err != nil {
			return nil, err
		}
		ids = append(ids, descendants...)
	}

	return ids, nil
}

func (r *DepartmentRepository) IsDescendantOf(ctx context.Context, potentialChildID, potentialParentID int64) (bool, error) {
	descendants, err := r.GetAllDescendants(ctx, potentialParentID)
	if err != nil {
		return false, err
	}

	for _, id := range descendants {
		if id == potentialChildID {
			return true, nil
		}
	}
	return false, nil
}
