package service

import (
	"context"
	"fmt"

	"org-structure-api/internal/domain"
	"org-structure-api/internal/models"
	"org-structure-api/internal/store"
	"org-structure-api/internal/validate"
)

// DepartmentService логика домена для департаментов и сотрудников.
type DepartmentService struct {
	Repo *store.DepartmentRepository
}

type CreateDepartmentInput struct {
	Name     string
	ParentID *int64
}

type CreateEmployeeInput struct {
	FullName string
	Position string
	HiredAt  *string
}

// TreeNode один узел дерева для ответа GET.
type TreeNode struct {
	Department models.Department
	Employees  []models.Employee
	Children   []TreeNode
}

type PatchDepartmentInput struct {
	NameSet     bool
	Name        *string
	ParentIDSet bool
	ParentID    *int64 // при ParentIDSet true значение nil значит корень
}

func (s *DepartmentService) CreateDepartment(ctx context.Context, in CreateDepartmentInput) (*models.Department, error) {
	name := validate.NormalizeDepartmentName(in.Name)
	var err error
	name, err = validate.ValidateNonEmptyLimitedString("name", name, false)
	if err != nil {
		return nil, err
	}
	if in.ParentID != nil {
		if *in.ParentID <= 0 {
			return nil, fmt.Errorf("%w: parent_id должен быть больше 0", domain.ErrBadRequest)
		}
		if _, err := s.Repo.GetDepartmentByID(ctx, *in.ParentID); err != nil {
			return nil, err
		}
	}
	d := &models.Department{
		Name:     name,
		ParentID: in.ParentID,
	}
	if err := s.Repo.CreateDepartment(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DepartmentService) CreateEmployee(ctx context.Context, departmentID int64, in CreateEmployeeInput) (*models.Employee, error) {
	if _, err := s.Repo.GetDepartmentByID(ctx, departmentID); err != nil {
		return nil, err
	}
	fullName, err := validate.ValidateNonEmptyLimitedString("full_name", in.FullName, true)
	if err != nil {
		return nil, err
	}
	position, err := validate.ValidateNonEmptyLimitedString("position", in.Position, true)
	if err != nil {
		return nil, err
	}
	hiredAt, err := validate.ParseHiredDate(in.HiredAt)
	if err != nil {
		return nil, err
	}
	e := &models.Employee{
		DepartmentID: departmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}
	if err := s.Repo.CreateEmployee(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *DepartmentService) GetDepartmentTree(ctx context.Context, id int64, depth int, includeEmployees bool) (*TreeNode, error) {
	root, err := s.Repo.GetDepartmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// Детей грузим пачками по уровням, сотрудники одним запросом по всем id поддерева.
	allDeptIDs := []int64{root.ID}
	childrenByParent := make(map[int64][]models.Department)
	current := []int64{root.ID}
	for level := 0; level < depth; level++ {
		if len(current) == 0 {
			break
		}
		batch, err := s.Repo.ListDepartmentsByParentIDs(ctx, current)
		if err != nil {
			return nil, err
		}
		next := make([]int64, 0, len(batch))
		for _, ch := range batch {
			if ch.ParentID == nil {
				continue
			}
			pid := *ch.ParentID
			childrenByParent[pid] = append(childrenByParent[pid], ch)
			allDeptIDs = append(allDeptIDs, ch.ID)
			next = append(next, ch.ID)
		}
		current = next
	}
	employeesByDept := make(map[int64][]models.Employee)
	if includeEmployees && len(allDeptIDs) > 0 {
		emps, err := s.Repo.ListEmployeesByDepartmentIDs(ctx, allDeptIDs)
		if err != nil {
			return nil, err
		}
		for _, e := range emps {
			employeesByDept[e.DepartmentID] = append(employeesByDept[e.DepartmentID], e)
		}
	}
	return assembleTreeNode(*root, depth, childrenByParent, employeesByDept, includeEmployees), nil
}

func assembleTreeNode(
	d models.Department,
	depthLeft int,
	childrenByParent map[int64][]models.Department,
	employeesByDept map[int64][]models.Employee,
	includeEmpl bool,
) *TreeNode {
	node := &TreeNode{Department: d, Children: []TreeNode{}}
	if includeEmpl {
		if em := employeesByDept[d.ID]; em != nil {
			node.Employees = em
		} else {
			node.Employees = []models.Employee{}
		}
	} else {
		node.Employees = []models.Employee{}
	}
	if depthLeft == 0 {
		return node
	}
	for _, ch := range childrenByParent[d.ID] {
		sub := assembleTreeNode(ch, depthLeft-1, childrenByParent, employeesByDept, includeEmpl)
		node.Children = append(node.Children, *sub)
	}
	return node
}

func (s *DepartmentService) PatchDepartment(ctx context.Context, id int64, in PatchDepartmentInput) (*models.Department, error) {
	d, err := s.Repo.GetDepartmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.NameSet {
		if in.Name == nil {
			return nil, fmt.Errorf("%w: name не может быть null", domain.ErrValidation)
		}
		name := validate.NormalizeDepartmentName(*in.Name)
		name, err = validate.ValidateNonEmptyLimitedString("name", name, false)
		if err != nil {
			return nil, err
		}
		d.Name = name
	}
	if in.ParentIDSet {
		newParent := in.ParentID
		if newParent != nil {
			if *newParent <= 0 {
				return nil, fmt.Errorf("%w: parent_id должен быть больше 0", domain.ErrBadRequest)
			}
			if *newParent == id {
				return nil, fmt.Errorf("%w: подразделение не может быть родителем самого себя", domain.ErrConflict)
			}
			if _, err := s.Repo.GetDepartmentByID(ctx, *newParent); err != nil {
				return nil, err
			}
			cycle, err := s.isUnder(ctx, id, *newParent)
			if err != nil {
				return nil, err
			}
			if cycle {
				return nil, fmt.Errorf("%w: нельзя сделать цикл в дереве подразделений", domain.ErrConflict)
			}
		}
		d.ParentID = newParent
	}
	if err := s.Repo.UpdateDepartment(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

// isUnder true если цепочка предков от ancestorID ведёт к nodeID или совпадает с ним.
func (s *DepartmentService) isUnder(ctx context.Context, nodeID, ancestorID int64) (bool, error) {
	cur := ancestorID
	for {
		if cur == nodeID {
			return true, nil
		}
		p, err := s.Repo.GetParentID(ctx, cur)
		if err != nil {
			return false, err
		}
		if p == nil {
			return false, nil
		}
		cur = *p
	}
}

func (s *DepartmentService) DeleteDepartment(ctx context.Context, id int64, mode string, reassignTo *int64) error {
	if _, err := s.Repo.GetDepartmentByID(ctx, id); err != nil {
		return err
	}
	switch mode {
	case "cascade":
		return s.Repo.DeleteDepartment(ctx, id)
	case "reassign":
		if reassignTo == nil {
			return fmt.Errorf("%w: reassign_to_department_id обязателен для mode=reassign", domain.ErrValidation)
		}
		if *reassignTo == id {
			return fmt.Errorf("%w: нельзя переназначить сотрудников в удаляемое подразделение", domain.ErrBadRequest)
		}
		if _, err := s.Repo.GetDepartmentByID(ctx, *reassignTo); err != nil {
			return err
		}
		nChildren, err := s.Repo.CountChildren(ctx, id)
		if err != nil {
			return err
		}
		if nChildren > 0 {
			return fmt.Errorf("%w: reassign доступен только для подразделений без дочерних", domain.ErrDepartmentHasChildren)
		}
		return s.Repo.ReassignEmployeesAndDeleteDepartment(ctx, id, *reassignTo)
	default:
		return fmt.Errorf("%w: неизвестный mode", domain.ErrBadRequest)
	}
}
