package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"example.com/protocol-run-coordinator/internal/model"
)

func decode(request *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	code := model.ErrorCodeOf(err)
	if errors.Is(err, http.ErrBodyNotAllowed) {
		status = http.StatusMethodNotAllowed
	}
	switch code {
	case model.CodeNotFound:
		status = http.StatusNotFound
	case model.CodeConflict, model.CodeTransition, model.CodeIncomplete:
		status = http.StatusConflict
	}
	writeJSON(writer, status, map[string]any{"error": err.Error(), "code": code})
}
