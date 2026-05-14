package httpserver

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"org-structure-api/internal/domain"
)

type errorBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, log *slog.Logger, status int, msg string) {
	if log != nil {
		log.Warn("http_error", "status", status, "msg", msg)
	}
	writeJSON(w, status, errorBody{Error: msg})
}

func mapDomainError(w http.ResponseWriter, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, log, http.StatusNotFound, "не найдено")
		return
	case errors.Is(err, domain.ErrDepartmentHasChildren):
		writeError(w, log, http.StatusUnprocessableEntity, err.Error())
		return
	case errors.Is(err, domain.ErrConflict):
		writeError(w, log, http.StatusConflict, err.Error())
		return
	case errors.Is(err, domain.ErrValidation), errors.Is(err, domain.ErrBadRequest):
		writeError(w, log, http.StatusBadRequest, err.Error())
		return
	default:
		if log != nil {
			log.Error("unhandled_error", "err", err)
		}
		writeError(w, log, http.StatusInternalServerError, "внутренняя ошибка")
	}
}
