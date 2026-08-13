package application

import (
	"errors"
	"net/http"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
)

type AppError struct {
	Err        error
	HTTPStatus int
	Code       string
}

func MapDomainError(err error) *AppError {
	switch {
	case errors.Is(err, domain.ErrActionUnknown):
		return &AppError{Err: err, HTTPStatus: http.StatusBadRequest, Code: "BAD_ACTION_CODE"}
	// Other - 500
	default:
		return &AppError{Err: err, HTTPStatus: http.StatusInternalServerError, Code: err.Error()} // для дебага будем выводить текст ошибки
	}
}
