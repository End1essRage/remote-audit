package http

import (
	"encoding/json"
	"net/http"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/application"
	"github.com/end1essrage/remote-bash-svc/helpers/logger"
)

func WriteAppError(w http.ResponseWriter, err error) {
	appErr := application.MapDomainError(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)

	// Безопасно формируем сообщение
	msg := appErr.Code
	if appErr.HTTPStatus >= 500 {
		// Для внутренних ошибок можно не раскрывать детали
		msg = "INTERNAL_ERROR"
	}

	if err := json.NewEncoder(w).Encode(map[string]string{
		"error": msg,
		"code":  appErr.Code,
	}); err != nil {
		logger.Log("common/interfaces/utils", "WriteAppError").Error(err)
	}
}

func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload) // Игнорируем ошибку энкодинга, не критично
}

func DecodeJSONBody(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request format",
			"code":  "VALIDATION_ERROR",
		})
		return false
	}
	return true
}
