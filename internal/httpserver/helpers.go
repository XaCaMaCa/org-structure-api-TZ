package httpserver

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
)

const maxJSONBodyBytes = 1 << 20

// readJSONBody читает тело с ограничением по размеру.
func readJSONBody(w http.ResponseWriter, log *slog.Logger, r *http.Request) ([]byte, bool) {
	b, err := io.ReadAll(io.LimitReader(r.Body, maxJSONBodyBytes))
	if err != nil {
		writeError(w, log, http.StatusBadRequest, "не удалось прочитать body")
		return nil, false
	}
	return b, true
}

// pathID64 достаёт положительный целый id из шаблона пути.
func pathID64(w http.ResponseWriter, log *slog.Logger, r *http.Request, param string) (int64, bool) {
	idStr := r.PathValue(param)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, log, http.StatusBadRequest, "некорректный id подразделения")
		return 0, false
	}
	return id, true
}

// decodeJSON заполняет dst из body или пишет ответ 400.
func decodeJSON(w http.ResponseWriter, log *slog.Logger, body []byte, dst any) bool {
	if err := json.Unmarshal(body, dst); err != nil {
		writeError(w, log, http.StatusBadRequest, "невалидный JSON")
		return false
	}
	return true
}
