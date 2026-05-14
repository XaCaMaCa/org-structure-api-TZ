package httpserver

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"org-structure-api/internal/models"
	"org-structure-api/internal/service"
)

type stubOrgAPI struct {
	createDept func(ctx context.Context, in service.CreateDepartmentInput) (*models.Department, error)
}

func (s *stubOrgAPI) CreateDepartment(ctx context.Context, in service.CreateDepartmentInput) (*models.Department, error) {
	if s.createDept != nil {
		return s.createDept(ctx, in)
	}
	return &models.Department{
		ID:        42,
		Name:      in.Name,
		ParentID:  in.ParentID,
		CreatedAt: time.Unix(1700000000, 0).UTC(),
	}, nil
}

func (s *stubOrgAPI) CreateEmployee(ctx context.Context, departmentID int64, in service.CreateEmployeeInput) (*models.Employee, error) {
	panic("not implemented")
}

func (s *stubOrgAPI) GetDepartmentTree(ctx context.Context, id int64, depth int, includeEmployees bool) (*service.TreeNode, error) {
	panic("not implemented")
}

func (s *stubOrgAPI) PatchDepartment(ctx context.Context, id int64, in service.PatchDepartmentInput) (*models.Department, error) {
	panic("not implemented")
}

func (s *stubOrgAPI) DeleteDepartment(ctx context.Context, id int64, mode string, reassignTo *int64) error {
	panic("not implemented")
}

func TestCreateDepartmentHandler_JSON(t *testing.T) {
	h := &Handlers{
		Log:     slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError})),
		Service: &stubOrgAPI{},
	}
	srv := httptest.NewServer(NewMux(h))
	t.Cleanup(srv.Close)

	res, err := http.Post(srv.URL+"/departments/", "application/json", bytes.NewBufferString(`{"name":"  Backend "}`))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusCreated, res.StatusCode)
}
