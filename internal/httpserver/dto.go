package httpserver

import (
	"time"

	"org-structure-api/internal/models"
	"org-structure-api/internal/service"
)

// departmentResponse поля департамента в JSON ответе.
type departmentResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	ParentID  *int64    `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
}

type employeeResponse struct {
	ID           int64     `json:"id"`
	DepartmentID int64     `json:"department_id"`
	FullName     string    `json:"full_name"`
	Position     string    `json:"position"`
	HiredAt      *string   `json:"hired_at,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type treeNodeResponse struct {
	Department departmentResponse `json:"department"`
	Employees  []employeeResponse `json:"employees"`
	Children   []treeNodeResponse `json:"children"`
}

func toDepartmentResponse(d models.Department) departmentResponse {
	return departmentResponse{
		ID:        d.ID,
		Name:      d.Name,
		ParentID:  d.ParentID,
		CreatedAt: d.CreatedAt.UTC(),
	}
}

func toEmployeeResponse(e models.Employee) employeeResponse {
	var hired *string
	if e.HiredAt != nil {
		s := e.HiredAt.UTC().Format(time.DateOnly)
		hired = &s
	}
	return employeeResponse{
		ID:           e.ID,
		DepartmentID: e.DepartmentID,
		FullName:     e.FullName,
		Position:     e.Position,
		HiredAt:      hired,
		CreatedAt:    e.CreatedAt.UTC(),
	}
}

func toTreeResponse(node *service.TreeNode) treeNodeResponse {
	if node == nil {
		return treeNodeResponse{}
	}
	emps := make([]employeeResponse, 0, len(node.Employees))
	for _, e := range node.Employees {
		emps = append(emps, toEmployeeResponse(e))
	}
	ch := make([]treeNodeResponse, 0, len(node.Children))
	for _, c := range node.Children {
		ch = append(ch, toTreeResponse(&c))
	}
	return treeNodeResponse{
		Department: toDepartmentResponse(node.Department),
		Employees:  emps,
		Children:   ch,
	}
}
