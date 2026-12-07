// Package httpx содержит общие помощники HTTP для сервисов.
package httpx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// MultipartOverhead — запас на границы multipart-формы поверх лимита файла.
const MultipartOverhead int64 = 1 << 20

// WriteJSON отправляет значение в ответ как JSON.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		// Заголовки уже отправлены: остаётся только прервать ответ.
		return
	}
}

// WriteError отправляет ошибку в едином виде.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}

// ReadJSON читает JSON из тела запроса и запрещает лишние поля.
func ReadJSON(r *http.Request, value any, limit int64) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, limit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return fmt.Errorf("разобрать JSON: %w", err)
	}
	return nil
}

// Health отвечает на проверку живости сервиса.
func Health(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
