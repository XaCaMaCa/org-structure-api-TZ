package store

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"org-structure-api/internal/domain"
	"org-structure-api/internal/models"
)

// DepartmentRepository доступ к таблицам через GORM.
type DepartmentRepository struct {
	DB *gorm.DB
}

func (r *DepartmentRepository) CreateDepartment(ctx context.Context, d *models.Department) error {
	if err := r.DB.WithContext(ctx).Create(d).Error; err != nil {
		if IsUniqueViolation(err) {
			return fmt.Errorf("%w: имя подразделения уже занято у этого родителя", domain.ErrConflict)
		}
		return err
	}
	return nil
}

func (r *DepartmentRepository) GetDepartmentByID(ctx context.Context, id int64) (*models.Department, error) {
	var d models.Department
	if err := r.DB.WithContext(ctx).First(&d, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *DepartmentRepository) UpdateDepartment(ctx context.Context, d *models.Department) error {
	if err := r.DB.WithContext(ctx).Save(d).Error; err != nil {
		if IsUniqueViolation(err) {
			return fmt.Errorf("%w: имя подразделения уже занято у этого родителя", domain.ErrConflict)
		}
		return err
	}
	return nil
}

func (r *DepartmentRepository) DeleteDepartment(ctx context.Context, id int64) error {
	res := r.DB.WithContext(ctx).Delete(&models.Department{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *DepartmentRepository) ListDepartmentsByParentIDs(ctx context.Context, parentIDs []int64) ([]models.Department, error) {
	if len(parentIDs) == 0 {
		return nil, nil
	}
	var out []models.Department
	if err := r.DB.WithContext(ctx).Model(&models.Department{}).
		Where("parent_id IN ?", parentIDs).
		Order("parent_id ASC, name ASC, id ASC").
		Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *DepartmentRepository) ListEmployeesByDepartmentIDs(ctx context.Context, departmentIDs []int64) ([]models.Employee, error) {
	if len(departmentIDs) == 0 {
		return nil, nil
	}
	var out []models.Employee
	if err := r.DB.WithContext(ctx).Model(&models.Employee{}).
		Where("department_id IN ?", departmentIDs).
		Order("department_id ASC, full_name ASC, id ASC").
		Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *DepartmentRepository) CountChildren(ctx context.Context, departmentID int64) (int64, error) {
	var n int64
	if err := r.DB.WithContext(ctx).Model(&models.Department{}).Where("parent_id = ?", departmentID).Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}

func (r *DepartmentRepository) CreateEmployee(ctx context.Context, e *models.Employee) error {
	return r.DB.WithContext(ctx).Create(e).Error
}

// ReassignEmployeesAndDeleteDepartment перенос сотрудников и удаление департамента в одной транзакции.
func (r *DepartmentRepository) ReassignEmployeesAndDeleteDepartment(ctx context.Context, fromDepartmentID, toDepartmentID int64) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Employee{}).
			Where("department_id = ?", fromDepartmentID).
			Update("department_id", toDepartmentID)
		if res.Error != nil {
			return res.Error
		}
		res2 := tx.Delete(&models.Department{}, fromDepartmentID)
		if res2.Error != nil {
			return res2.Error
		}
		if res2.RowsAffected == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
}

func (r *DepartmentRepository) GetParentID(ctx context.Context, id int64) (*int64, error) {
	var d models.Department
	if err := r.DB.WithContext(ctx).Select("parent_id").First(&d, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return d.ParentID, nil
}
