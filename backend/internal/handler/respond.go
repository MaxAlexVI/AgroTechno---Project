package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/models"
)

type errorBody struct {
	Error  string            `json:"error"`
	Code   string            `json:"code"`
	Fields map[string]string `json:"fields,omitempty"`
}

// WriteJSON пишет ответ API.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// WriteError сериализует AppError. Неизвестная ошибка логируется и уходит клиенту как 500 без деталей.
func WriteError(log *slog.Logger, w http.ResponseWriter, err error) {
	var app *models.AppError
	if errors.As(err, &app) && app != nil {
		if app.Status >= http.StatusInternalServerError && log != nil {
			log.Error("внутренняя ошибка", "code", app.Code)
		}
		writeApp(w, app)
		return
	}
	if log != nil {
		log.Error("внутренняя ошибка", "error", err)
	}
	writeApp(w, models.Internal())
}

func writeApp(w http.ResponseWriter, app *models.AppError) {
	WriteJSON(w, app.Status, errorBody{
		Error:  app.Message,
		Code:   app.Code,
		Fields: app.Fields,
	})
}

// NotFound — неизвестный маршрут в едином формате ошибок.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	writeApp(w, models.NotFound())
}

// MethodNotAllowed — недопустимый метод в том же JSON.
// Отдельного кода в разделе 7.1 нет, поэтому используется not_found.
func MethodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, http.StatusMethodNotAllowed, errorBody{
		Error: "Метод не поддерживается",
		Code:  models.CodeNotFound,
	})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return models.InvalidJSON()
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return models.InvalidJSON()
	}
	return nil
}

// decodeJSONOptional принимает пустое тело. Непустой JSON проверяется так же, как decodeJSON.
func decodeJSONOptional(r *http.Request, dst any) error {
	data, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err != nil {
		return models.InvalidJSON()
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return models.InvalidJSON()
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return models.InvalidJSON()
	}
	return nil
}
