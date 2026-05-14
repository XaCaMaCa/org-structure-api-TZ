package models

import "time"

// Department таблица departments в базе.
type Department struct {
	ID        int64     `gorm:"column:id;primaryKey" json:"id"`
	Name      string    `gorm:"column:name;type:varchar(200);not null" json:"name"`
	ParentID  *int64    `gorm:"column:parent_id" json:"parent_id"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Department) TableName() string {
	return "departments"
}

// Employee таблица employees в базе.
type Employee struct {
	ID           int64      `gorm:"column:id;primaryKey" json:"id"`
	DepartmentID int64      `gorm:"column:department_id;not null;index" json:"department_id"`
	FullName     string     `gorm:"column:full_name;type:varchar(200);not null" json:"full_name"`
	Position     string     `gorm:"column:position;type:varchar(200);not null" json:"position"`
	HiredAt      *time.Time `gorm:"column:hired_at;type:date" json:"hired_at,omitempty"`
	CreatedAt    time.Time  `gorm:"column:created_at" json:"created_at"`
}

func (Employee) TableName() string {
	return "employees"
}
