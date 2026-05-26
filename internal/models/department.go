package models

import (
	"time"
)

type Department struct {
	ID        int64      `json:"id" gorm:"primaryKey"`
	Name      string     `json:"name" gorm:"type:varchar(200);not null"`
	ParentID  *int64     `json:"parent_id,omitempty" gorm:"index"`
	CreatedAt time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Parent    *Department  `json:"-" gorm:"foreignKey:ParentID"`
	Children  []Department `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Employees []Employee   `json:"employees,omitempty" gorm:"foreignKey:DepartmentID"`
}

func (Department) TableName() string {
	return "departments"
}
