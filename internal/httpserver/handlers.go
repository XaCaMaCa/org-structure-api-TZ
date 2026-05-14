package httpserver

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"org-structure-api/internal/service"
)

// Handlers обрабатывает HTTP запросы к API оргструктуры.
type Handlers struct {
	Log     *slog.Logger
	Service OrgAPI
}

type createDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type createEmployeeRequest struct {
	FullName string  `json:"full_name"`
	Position string  `json:"position"`
	HiredAt  *string `json:"hired_at"`
}

func (h *Handlers) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	body, ok := readJSONBody(w, h.Log, r)
	if !ok {
		return
	}
	var req createDepartmentRequest
	if !decodeJSON(w, h.Log, body, &req) {
		return
	}
	d, err := h.Service.CreateDepartment(r.Context(), service.CreateDepartmentInput{
		Name:     req.Name,
		ParentID: req.ParentID,
	})
	if err != nil {
		mapDomainError(w, h.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, toDepartmentResponse(*d))
}

func (h *Handlers) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	deptID, ok := pathID64(w, h.Log, r, "id")
	if !ok {
		return
	}
	body, ok := readJSONBody(w, h.Log, r)
	if !ok {
		return
	}
	var req createEmployeeRequest
	if !decodeJSON(w, h.Log, body, &req) {
		return
	}
	e, err := h.Service.CreateEmployee(r.Context(), deptID, service.CreateEmployeeInput{
		FullName: req.FullName,
		Position: req.Position,
		HiredAt:  req.HiredAt,
	})
	if err != nil {
		mapDomainError(w, h.Log, err)
		return
	}
	writeJSON(w, http.StatusCreated, toEmployeeResponse(*e))
}

func (h *Handlers) GetDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID64(w, h.Log, r, "id")
	if !ok {
		return
	}
	depth, err := parseDepth(r.URL.Query().Get("depth"))
	if err != nil {
		writeError(w, h.Log, http.StatusBadRequest, err.Error())
		return
	}
	includeEmployees, err := parseBoolDefault(r.URL.Query().Get("include_employees"), true)
	if err != nil {
		writeError(w, h.Log, http.StatusBadRequest, err.Error())
		return
	}
	tree, err := h.Service.GetDepartmentTree(r.Context(), id, depth, includeEmployees)
	if err != nil {
		mapDomainError(w, h.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, toTreeResponse(tree))
}

func (h *Handlers) PatchDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID64(w, h.Log, r, "id")
	if !ok {
		return
	}
	body, ok := readJSONBody(w, h.Log, r)
	if !ok {
		return
	}
	patch, err := decodePatchDepartment(body)
	if err != nil {
		mapDomainError(w, h.Log, err)
		return
	}
	d, err := h.Service.PatchDepartment(r.Context(), id, patch)
	if err != nil {
		mapDomainError(w, h.Log, err)
		return
	}
	writeJSON(w, http.StatusOK, toDepartmentResponse(*d))
}

func (h *Handlers) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID64(w, h.Log, r, "id")
	if !ok {
		return
	}
	q := r.URL.Query()
	mode := strings.TrimSpace(q.Get("mode"))
	if mode == "" {
		writeError(w, h.Log, http.StatusBadRequest, "query mode обязателен: cascade|reassign")
		return
	}
	var reassignTo *int64
	if raw := strings.TrimSpace(q.Get("reassign_to_department_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			writeError(w, h.Log, http.StatusBadRequest, "некорректный reassign_to_department_id")
			return
		}
		reassignTo = &v
	}
	if err := h.Service.DeleteDepartment(r.Context(), id, mode, reassignTo); err != nil {
		mapDomainError(w, h.Log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseDepth(raw string) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return 1, nil
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, errors.New("некорректный depth")
	}
	if v < 1 {
		return 0, errors.New("depth должен быть от 1 до 5")
	}
	if v > 5 {
		return 0, errors.New("depth должен быть от 1 до 5")
	}
	return v, nil
}

func parseBoolDefault(raw string, def bool) (bool, error) {
	s := strings.TrimSpace(strings.ToLower(raw))
	if s == "" {
		return def, nil
	}
	switch s {
	case "true", "1", "yes", "y":
		return true, nil
	case "false", "0", "no", "n":
		return false, nil
	default:
		return false, errors.New("некорректный include_employees")
	}
}
