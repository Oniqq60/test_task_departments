package models

import (
	"time"
)

type Employee struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	DepartmentID int64      `json:"department_id" gorm:"not null;index"`
	FullName     string     `json:"full_name" gorm:"type:varchar(200);not null"`
	Position     string     `json:"position" gorm:"type:varchar(200);not null"`
	HiredAt      *time.Time `json:"hired_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Department Department `json:"-" gorm:"foreignKey:DepartmentID"`
}

func (Employee) TableName() string {
	return "employees"
}
