package httpserver

import (
	"context"

	"org-structure-api/internal/models"
	"org-structure-api/internal/service"
)

// OrgAPI описывает сервис чтобы в тестах подставлять заглушку.
type OrgAPI interface {
	CreateDepartment(ctx context.Context, in service.CreateDepartmentInput) (*models.Department, error)
	CreateEmployee(ctx context.Context, departmentID int64, in service.CreateEmployeeInput) (*models.Employee, error)
	GetDepartmentTree(ctx context.Context, id int64, depth int, includeEmployees bool) (*service.TreeNode, error)
	PatchDepartment(ctx context.Context, id int64, in service.PatchDepartmentInput) (*models.Department, error)
	DeleteDepartment(ctx context.Context, id int64, mode string, reassignTo *int64) error
}
