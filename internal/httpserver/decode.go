package httpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"org-structure-api/internal/domain"
	"org-structure-api/internal/service"
)

// Разбор тела PATCH так чтобы отличить пропуск поля от явного null у parent_id.
func decodePatchDepartment(raw []byte) (service.PatchDepartmentInput, error) {
	var m map[string]json.RawMessage
	if len(strings.TrimSpace(string(raw))) == 0 {
		return service.PatchDepartmentInput{}, fmt.Errorf("%w: пустое тело PATCH", domain.ErrBadRequest)
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return service.PatchDepartmentInput{}, fmt.Errorf("%w: невалидный JSON", domain.ErrBadRequest)
	}
	out := service.PatchDepartmentInput{}
	if v, ok := m["name"]; ok {
		out.NameSet = true
		if string(v) == "null" {
			return out, fmt.Errorf("%w: name не может быть null", domain.ErrValidation)
		}
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return out, fmt.Errorf("%w: name должен быть строкой", domain.ErrBadRequest)
		}
		out.Name = &s
	}
	if v, ok := m["parent_id"]; ok {
		out.ParentIDSet = true
		if string(v) == "null" {
			out.ParentID = nil
		} else {
			var pid int64
			if err := json.Unmarshal(v, &pid); err != nil {
				return out, fmt.Errorf("%w: parent_id должен быть числом или null", domain.ErrBadRequest)
			}
			if pid <= 0 {
				return out, fmt.Errorf("%w: parent_id должен быть null или целым > 0", domain.ErrBadRequest)
			}
			out.ParentID = &pid
		}
	}
	if !out.NameSet && !out.ParentIDSet {
		return out, fmt.Errorf("%w: укажите хотя бы одно из полей name, parent_id", domain.ErrBadRequest)
	}
	return out, nil
}
