package domain

import "errors"

var (
	ErrNotFound            = errors.New("not_found")
	ErrConflict            = errors.New("conflict")
	ErrValidation          = errors.New("validation")
	ErrBadRequest          = errors.New("bad_request")
	ErrDepartmentHasChildren = errors.New("department_has_children")
)
