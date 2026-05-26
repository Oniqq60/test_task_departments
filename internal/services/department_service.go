package services

import (
	"context"
	"errors"
	"strings"

	"org-structure-api/internal/models"
	"org-structure-api/internal/repositories"
)

var (
	ErrEmptyName          = errors.New("name cannot be empty")
	ErrNameTooLong        = errors.New("name is too long (max 200 characters)")
	ErrDuplicateName      = errors.New("a department with this name already exists under the same parent")
	ErrSelfParent         = errors.New("a department cannot be its own parent")
	ErrCycleDetected      = errors.New("cannot create a cycle in the department hierarchy")
	ErrInvalidDepth       = errors.New("depth must be between 1 and 5")
	ErrInvalidDeleteMode  = errors.New("invalid delete mode, must be 'cascade' or 'reassign'")
	ErrReassignIDRequired = errors.New("reassign_to_department_id is required for reassign mode")
	ErrTargetNotFound     = errors.New("target department not found")
)

type DepartmentService struct {
	repo *repositories.DepartmentRepository
}

func NewDepartmentService(repo *repositories.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) CreateDepartment(ctx context.Context, req *models.CreateDepartmentRequest) (*models.Department, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrEmptyName
	}
	if len(name) > 200 {
		return nil, ErrNameTooLong
	}

	exists, err := s.repo.ExistsWithSameNameUnderParent(ctx, name, req.ParentID, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDuplicateName
	}

	dept := &models.Department{
		Name:     name,
		ParentID: req.ParentID,
	}

	if err := s.repo.Create(ctx, dept); err != nil {
		return nil, err
	}

	return dept, nil
}

func (s *DepartmentService) GetDepartment(ctx context.Context, id int64, depth int, includeEmployees bool) (*models.DepartmentResponse, error) {
	if depth < 1 || depth > 5 {
		return nil, ErrInvalidDepth
	}

	dept, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	response := &models.DepartmentResponse{
		ID:        dept.ID,
		Name:      dept.Name,
		ParentID:  dept.ParentID,
		CreatedAt: dept.CreatedAt,
	}

	if includeEmployees {
		empRepo := repositories.NewEmployeeRepository(s.repo.GetDB())
		employees, err := empRepo.GetByDepartmentID(ctx, id)
		if err != nil {
			return nil, err
		}

		response.Employees = make([]models.EmployeeResponse, len(employees))
		for i, emp := range employees {
			response.Employees[i] = models.EmployeeResponse{
				ID:           emp.ID,
				DepartmentID: emp.DepartmentID,
				FullName:     emp.FullName,
				Position:     emp.Position,
				HiredAt:      emp.HiredAt,
				CreatedAt:    emp.CreatedAt,
			}
		}
	}

	children, err := s.repo.GetChildren(ctx, id, depth)
	if err != nil {
		return nil, err
	}

	response.Children = s.buildDepartmentTreeResponse(ctx, children, depth-1, includeEmployees)

	return response, nil
}

func (s *DepartmentService) buildDepartmentTreeResponse(ctx context.Context, depts []models.Department, remainingDepth int, includeEmployees bool) []models.DepartmentResponse {
	if len(depts) == 0 || remainingDepth < 0 {
		return nil
	}

	result := make([]models.DepartmentResponse, 0, len(depts))

	for _, dept := range depts {
		resp := models.DepartmentResponse{
			ID:        dept.ID,
			Name:      dept.Name,
			ParentID:  dept.ParentID,
			CreatedAt: dept.CreatedAt,
		}

		if includeEmployees {
			empRepo := repositories.NewEmployeeRepository(s.repo.GetDB())
			employees, _ := empRepo.GetByDepartmentID(ctx, dept.ID)
			resp.Employees = make([]models.EmployeeResponse, len(employees))
			for i, emp := range employees {
				resp.Employees[i] = models.EmployeeResponse{
					ID:           emp.ID,
					DepartmentID: emp.DepartmentID,
					FullName:     emp.FullName,
					Position:     emp.Position,
					HiredAt:      emp.HiredAt,
					CreatedAt:    emp.CreatedAt,
				}
			}
		}

		if remainingDepth > 0 && len(dept.Children) > 0 {
			resp.Children = s.buildDepartmentTreeResponse(ctx, dept.Children, remainingDepth-1, includeEmployees)
		}

		result = append(result, resp)
	}

	return result
}

func (s *DepartmentService) UpdateDepartment(ctx context.Context, id int64, req *models.UpdateDepartmentRequest) (*models.Department, error) {
	dept, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			return nil, ErrEmptyName
		}
		if len(name) > 200 {
			return nil, ErrNameTooLong
		}

		exists, err := s.repo.ExistsWithSameNameUnderParent(ctx, name, dept.ParentID, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrDuplicateName
		}

		dept.Name = name
	}

	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, ErrSelfParent
		}

		_, err := s.repo.GetByID(ctx, *req.ParentID)
		if err != nil {
			return nil, ErrTargetNotFound
		}

		isDescendant, err := s.repo.IsDescendantOf(ctx, *req.ParentID, id)
		if err != nil {
			return nil, err
		}
		if isDescendant {
			return nil, ErrCycleDetected
		}

		exists, err := s.repo.ExistsWithSameNameUnderParent(ctx, dept.Name, req.ParentID, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrDuplicateName
		}

		dept.ParentID = req.ParentID
	}

	if err := s.repo.Update(ctx, dept); err != nil {
		return nil, err
	}

	return dept, nil
}

func (s *DepartmentService) DeleteDepartment(ctx context.Context, id int64, mode string, reassignToID *int64) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	switch mode {
	case "cascade":
		descendants, err := s.repo.GetAllDescendants(ctx, id)
		if err != nil {
			return err
		}

		for _, descID := range descendants {
			if err := s.repo.Delete(ctx, descID); err != nil {
				return err
			}
		}

		return s.repo.Delete(ctx, id)

	case "reassign":
		if reassignToID == nil {
			return ErrReassignIDRequired
		}

		_, err := s.repo.GetByID(ctx, *reassignToID)
		if err != nil {
			return ErrTargetNotFound
		}

		empRepo := repositories.NewEmployeeRepository(s.repo.GetDB())
		if err := empRepo.ReassignToDepartment(ctx, id, *reassignToID); err != nil {
			return err
		}

		dept, _ := s.repo.GetByID(ctx, id)
		children, _ := s.repo.GetByParentID(ctx, &id)
		for _, child := range children {
			child.ParentID = dept.ParentID
			s.repo.Update(ctx, &child)
		}

		return s.repo.Delete(ctx, id)

	default:
		return ErrInvalidDeleteMode
	}
}
