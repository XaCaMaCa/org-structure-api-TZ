//go:build integration

package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	stdlog "log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"org-structure-api/dbmigrations"
	"org-structure-api/internal/service"
	"org-structure-api/internal/store"
)

// integrationServer поднимает httptest с реальным Postgres.
// DSN: переменная INTEGRATION_DATABASE_URL или postgres://app:app@127.0.0.1:5432/org?sslmode=disable (как в docker-compose).
// Если БД недоступна, тест пропускается. Перед каждым тестом таблицы очищаются.
func integrationServer(t *testing.T) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dsn := os.Getenv("INTEGRATION_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://app:app@127.0.0.1:5432/org?sslmode=disable"
	}

	db, err := store.OpenPostgres(ctx, dsn)
	if err != nil {
		t.Skipf("Postgres недоступен (%v). Поднимите: docker compose up -d postgres или задайте INTEGRATION_DATABASE_URL", err)
	}
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	sqlDB, err := db.DB()
	require.NoError(t, err)

	goose.SetBaseFS(dbmigrations.FS)
	t.Cleanup(func() { goose.SetBaseFS(nil) })
	require.NoError(t, goose.SetDialect("postgres"))
	goose.SetLogger(stdlog.New(io.Discard, "", 0))
	require.NoError(t, goose.UpContext(ctx, sqlDB, "."))

	truncateOrgTables(t, db)

	repo := &store.DepartmentRepository{DB: db}
	svc := &service.DepartmentService{Repo: repo}
	h := &Handlers{
		Log:     slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError})),
		Service: svc,
	}
	srv := httptest.NewServer(NewMux(h))
	t.Cleanup(srv.Close)
	return srv.URL
}

// truncateOrgTables очищает данные между интеграционными сценариями.
func truncateOrgTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	require.NoError(t, db.Exec("TRUNCATE TABLE departments RESTART IDENTITY CASCADE").Error)
}

func intPostDepartment(t *testing.T, base, name string, parentID *int64) int64 {
	t.Helper()
	var buf bytes.Buffer
	if parentID == nil {
		_, _ = fmt.Fprintf(&buf, `{"name":%q}`, name)
	} else {
		_, _ = fmt.Fprintf(&buf, `{"name":%q,"parent_id":%d}`, name, *parentID)
	}
	res, err := http.Post(base+"/departments/", "application/json", &buf)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	bodyBytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.StatusCode, string(bodyBytes))
	var out struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(bodyBytes, &out))
	return out.ID
}

func readBodyString(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return string(b)
}

func TestIntegration_duplicateDepartmentNameSameParent(t *testing.T) {
	base := integrationServer(t)
	intPostDepartment(t, base, "DupRoot", nil)

	res, err := http.Post(base+"/departments/", "application/json", bytes.NewBufferString(`{"name":"DupRoot"}`))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusConflict, res.StatusCode, readBodyString(t, res))
}

func TestIntegration_patchCycleConflict(t *testing.T) {
	base := integrationServer(t)
	idA := intPostDepartment(t, base, "A", nil)
	idB := intPostDepartment(t, base, "B", &idA)
	idC := intPostDepartment(t, base, "C", &idB)

	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/departments/%d", base, idA), bytes.NewBufferString(fmt.Sprintf(`{"parent_id":%d}`, idC)))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusConflict, res.StatusCode, readBodyString(t, res))
}

func TestIntegration_deleteCascadeRemovesSubtree(t *testing.T) {
	base := integrationServer(t)
	idA := intPostDepartment(t, base, "RootCascade", nil)
	idB := intPostDepartment(t, base, "ChildCascade", &idA)

	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/departments/%d?mode=cascade", base, idA), nil)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusNoContent, res.StatusCode)

	res2, err := http.Get(fmt.Sprintf("%s/departments/%d", base, idB))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res2.Body.Close() })
	require.Equal(t, http.StatusNotFound, res2.StatusCode)
}

func TestIntegration_depthAboveMaxBadRequest(t *testing.T) {
	base := integrationServer(t)
	id := intPostDepartment(t, base, "DepthDept", nil)

	res, err := http.Get(fmt.Sprintf("%s/departments/%d?depth=6", base, id))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusBadRequest, res.StatusCode, readBodyString(t, res))
}

func TestIntegration_reassignWithChildrenUnprocessable(t *testing.T) {
	base := integrationServer(t)
	idA := intPostDepartment(t, base, "RootRe", nil)
	idB := intPostDepartment(t, base, "MidRe", &idA)
	_ = intPostDepartment(t, base, "LeafRe", &idB)

	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/departments/%d?mode=reassign&reassign_to_department_id=%d", base, idB, idA), nil)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusUnprocessableEntity, res.StatusCode, readBodyString(t, res))
}
