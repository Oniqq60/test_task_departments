package models

import "time"

type CreateDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id,omitempty"`
}

type UpdateDepartmentRequest struct {
	Name     string `json:"name,omitempty"`
	ParentID *int64 `json:"parent_id,omitempty"`
}

type CreateEmployeeRequest struct {
	FullName string     `json:"full_name"`
	Position string     `json:"position"`
	HiredAt  *time.Time `json:"hired_at,omitempty"`
}

type DeleteDepartmentParams struct {
	Mode                   string `form:"mode"`
	ReassignToDepartmentID *int64 `form:"reassign_to_department_id,omitempty"`
}

type GetDepartmentParams struct {
	Depth            int  `form:"depth"`
	IncludeEmployees bool `form:"include_employees"`
}

type DepartmentResponse struct {
	ID        int64              `json:"id"`
	Name      string             `json:"name"`
	ParentID  *int64             `json:"parent_id,omitempty"`
	CreatedAt time.Time          `json:"created_at"`
	Employees []EmployeeResponse `json:"employees,omitempty"`
	Children  []DepartmentResponse `json:"children,omitempty"`
}

type EmployeeResponse struct {
	ID           int64      `json:"id"`
	DepartmentID int64      `json:"department_id"`
	FullName     string     `json:"full_name"`
	Position     string     `json:"position"`
	HiredAt      *time.Time `json:"hired_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}
